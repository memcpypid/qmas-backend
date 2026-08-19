package repository

import (
	"berita-service/internal/config"
	"berita-service/internal/entity"
	"berita-service/internal/service"
	"context"
	"errors"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type beritaRepository struct{}

func NewBeritaRepository() service.BeritaRepository {
	return &beritaRepository{}
}

func (r *beritaRepository) coll() *mongo.Collection {
	return config.Mongo.Database(os.Getenv("MONGO_DB_NAME")).Collection("berita")
}

func (r *beritaRepository) GetAll(filter service.BeritaFilter) ([]entity.Berita, error) {
	f := bson.M{}
	if filter.StartDate != "" && filter.EndDate != "" {
		start, e1 := time.Parse("2006-01-02", filter.StartDate)
		end, e2 := time.Parse("2006-01-02", filter.EndDate)
		if e1 == nil && e2 == nil {
			f["tanggal_terbit"] = bson.M{"$gte": start, "$lte": end}
		}
	}
	if filter.Status != "" {
		f["status"] = filter.Status
	}
	if filter.Publish == "true" || filter.Publish == "1" {
		f["publish"] = true
	} else if filter.Publish == "false" || filter.Publish == "0" {
		f["publish"] = false
	}
	if filter.Kategori != "" {
		f["kategori"] = filter.Kategori
	}

	cursor, err := r.coll().Find(context.TODO(), f)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var list []entity.Berita
	if err = cursor.All(context.TODO(), &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *beritaRepository) GetByID(id string) (*entity.Berita, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("ID tidak valid")
	}
	var b entity.Berita
	if err = r.coll().FindOne(context.TODO(), bson.M{"_id": objID}).Decode(&b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *beritaRepository) GetBySlug(slug string) (*entity.Berita, error) {
	var b entity.Berita
	if err := r.coll().FindOne(context.TODO(), bson.M{"slug": slug, "publish": true}).Decode(&b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *beritaRepository) GetRelated(slug, kategori string) ([]entity.Berita, error) {
	cursor, err := r.coll().Find(context.TODO(), bson.M{
		"slug": bson.M{"$ne": slug}, "publish": true, "kategori": kategori,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	var list []entity.Berita
	for cursor.Next(context.TODO()) {
		var b entity.Berita
		if err = cursor.Decode(&b); err == nil {
			list = append(list, b)
		}
	}
	return list, nil
}

func (r *beritaRepository) Create(b *entity.Berita) error {
	_, err := r.coll().InsertOne(context.TODO(), b)
	return err
}

func (r *beritaRepository) Update(id string, input service.UpdateBeritaInput) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("ID tidak valid")
	}
	set := bson.M{
		"judul": input.Judul, "slug": input.Slug, "deskripsi1": input.Deskripsi1,
		"deskripsi2": input.Deskripsi2, "deskripsi3": input.Deskripsi3,
		"konten_lengkap": input.KontenLengkap, "publish": input.Publish,
		"status": input.Status, "tanggal_terbit": input.TanggalTerbit,
		"kategori": input.Kategori, "wilayah_id": input.WilayahID,
		"daerah_id": input.DaerahID, "updated_at": time.Now(),
	}
	if len(input.MediaURLs) > 0 {
		var media []entity.MediaBerita
		for _, url := range input.MediaURLs {
			media = append(media, entity.MediaBerita{ID: primitive.NewObjectID(), ImageURL: url})
		}
		set["media"] = media
	}
	_, err = r.coll().UpdateOne(context.TODO(), bson.M{"_id": objID}, bson.M{"$set": set})
	return err
}

func (r *beritaRepository) Delete(id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("ID tidak valid")
	}
	_, err = r.coll().DeleteOne(context.TODO(), bson.M{"_id": objID})
	return err
}

func (r *beritaRepository) DeleteMedia(beritaID, mediaID string) error {
	bID, err := primitive.ObjectIDFromHex(beritaID)
	if err != nil {
		return errors.New("ID berita tidak valid")
	}
	mID, err := primitive.ObjectIDFromHex(mediaID)
	if err != nil {
		return errors.New("ID media tidak valid")
	}
	result, err := r.coll().UpdateOne(
		context.TODO(),
		bson.M{"_id": bID},
		bson.M{"$pull": bson.M{"media": bson.M{"_id": mID}}},
	)
	if err != nil {
		return err
	}
	if result.ModifiedCount == 0 {
		return errors.New("media tidak ditemukan")
	}
	return nil
}
