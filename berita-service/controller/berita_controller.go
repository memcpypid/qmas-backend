package controller

import (
	"berita-service/config"
	"berita-service/helper"
	"berita-service/models"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func getBeritaCollection() *mongo.Collection {
	return config.Mongo.Database(os.Getenv("MONGO_DB_NAME")).Collection("berita")
}

func CreateBerita(c *gin.Context) {
	userIDRaw, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}

	userIDStr, ok := userIDRaw.(string)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "Format user ID tidak valid!", "Token korup")
		return
	}

	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal parsing form-data"})
		return
	}
	judul := c.PostForm("judul")
	slug := c.PostForm("slug")
	deskripsi1 := c.PostForm("deskripsi1")
	deskripsi2 := c.PostForm("deskripsi2")
	deskripsi3 := c.PostForm("deskripsi3")
	konten := c.PostForm("konten_lengkap")
	kategori := c.PostForm("kategori")
	publish := c.PostForm("publish") == "true"
	status := c.PostForm("status")
	tanggalStr := c.PostForm("tanggal_terbit")
	layout := "2006-01-02"
	tanggalTerbit, err := time.Parse(layout, tanggalStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (RFC3339)"})
		return
	}
	wilayahID := c.PostForm("wilayah_id")
	daerahID := c.PostForm("daerah_id")
	form, _ := c.MultipartForm()
	files := form.File["files[]"]
	var mediaList []models.MediaBerita

	for _, file := range files {
		filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
		savePath := filepath.Join("uploads/berita", filename)

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan file"})
			return
		}

		media := models.MediaBerita{
			ID:       primitive.NewObjectID(),
			ImageURL: "/uploads/berita/" + filename,
		}
		mediaList = append(mediaList, media)
	}
	berita := models.Berita{
		ID:            primitive.NewObjectID(),
		Judul:         judul,
		Slug:          slug,
		Deskripsi1:    deskripsi1,
		Deskripsi2:    deskripsi2,
		Deskripsi3:    deskripsi3,
		KontenLengkap: konten,
		Publish:       publish,
		Status:        status,
		TanggalTerbit: tanggalTerbit,
		Kategori:      kategori,
		WilayahID:     wilayahID,
		DaerahID:      daerahID,
		PenulisID:     userIDStr,
		Media:         mediaList,
		ViewCount:     0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	collection := getBeritaCollection()
	_, err = collection.InsertOne(context.TODO(), berita)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan ke database"})
		return
	}

	helper.Success(c, http.StatusOK, "Berita berhasil ditambahkan", berita)
}

func GetAllBerita(c *gin.Context) {
	collection := getBeritaCollection()
	cursor, err := collection.Find(context.TODO(), bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
		return
	}
	defer cursor.Close(context.TODO())

	var list []models.Berita
	if err := cursor.All(context.TODO(), &list); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal parsing data"})
		return
	}

	helper.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", list)
}

func GetBeritaByID(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	var berita models.Berita
	collection := getBeritaCollection()
	err = collection.FindOne(context.TODO(), bson.M{"_id": objID}).Decode(&berita)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	helper.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", berita)
}

func UpdateBerita(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		helper.Error(c, http.StatusBadRequest, "ID tidak boleh kosong", "Parameter id dibutuhkan")
		return
	}
	fmt.Println(id)
	userIDRaw, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}

	userIDStr, ok := userIDRaw.(string)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "Format user ID tidak valid!", "Token korup")
		return
	}

	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal parsing form-data"})
		return
	}

	judul := c.PostForm("judul")
	slug := c.PostForm("slug")
	deskripsi1 := c.PostForm("deskripsi1")
	deskripsi2 := c.PostForm("deskripsi2")
	deskripsi3 := c.PostForm("deskripsi3")
	konten := c.PostForm("konten_lengkap")
	kategori := c.PostForm("kategori")
	publish := c.PostForm("publish") == "true"
	status := c.PostForm("status")
	tanggalStr := c.PostForm("tanggal_terbit")
	wilayahID := c.PostForm("wilayah_id")
	daerahID := c.PostForm("daerah_id")

	layout := "2006-01-02"
	tanggalTerbit, err := time.Parse(layout, tanggalStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal tidak valid (RFC3339)"})
		return
	}

	form, _ := c.MultipartForm()
	files := form.File["files[]"]
	var mediaList []models.MediaBerita

	// Simpan file-file baru jika ada
	for _, file := range files {
		filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
		savePath := filepath.Join("uploads/berita", filename)

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan file"})
			return
		}

		media := models.MediaBerita{
			ID:       primitive.NewObjectID(),
			ImageURL: "/uploads/berita/" + filename,
		}
		mediaList = append(mediaList, media)
	}
	ids, _ := primitive.ObjectIDFromHex(id)
	fmt.Println(ids)
	fmt.Println(id)
	collection := getBeritaCollection()
	filter := bson.M{"_id": ids}
	update := bson.M{
		"$set": bson.M{
			"judul":          judul,
			"slug":           slug,
			"deskripsi1":     deskripsi1,
			"deskripsi2":     deskripsi2,
			"deskripsi3":     deskripsi3,
			"konten_lengkap": konten,
			"publish":        publish,
			"status":         status,
			"tanggal_terbit": tanggalTerbit,
			"kategori":       kategori,
			"wilayah_id":     wilayahID,
			"daerah_id":      daerahID,
			"penulis_id":     userIDStr,
			"updated_at":     time.Now(),
		},
	}

	if len(mediaList) > 0 {
		update["$set"].(bson.M)["media"] = mediaList
	}

	result, err := collection.UpdateOne(context.TODO(), filter, update)
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate berita atau ID tidak ditemukan"})
		return
	}

	helper.Success(c, http.StatusOK, "Berita berhasil diupdate", gin.H{"id": id})
}

func DeleteBerita(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	collection := getBeritaCollection()
	_, err = collection.DeleteOne(context.TODO(), bson.M{"_id": objID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data"})
		return
	}

	helper.Success(c, http.StatusOK, "Data Artikel Berhasil Dihapus!", nil)
}
func DeleteMediaBerita(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	beritaID := c.Param("berita_id")
	mediaID := c.Param("media_id")

	beritaObjectID, err := primitive.ObjectIDFromHex(beritaID)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "ID berita tidak valid", err.Error())
		return
	}

	mediaObjectID, err := primitive.ObjectIDFromHex(mediaID)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "ID media tidak valid", err.Error())
		return
	}

	collection := getBeritaCollection()

	filter := bson.M{"_id": beritaObjectID}
	update := bson.M{
		"$pull": bson.M{
			"media": bson.M{"_id": mediaObjectID},
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus media", err.Error())
		return
	}

	if result.ModifiedCount == 0 {
		helper.Error(c, http.StatusNotFound, "Media tidak ditemukan atau sudah dihapus", "")
		return
	}

	helper.Success(c, http.StatusOK, "Media berhasil dihapus", nil)
}
