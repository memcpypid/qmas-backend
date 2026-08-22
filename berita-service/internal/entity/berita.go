package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Berita struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	Judul         string             `bson:"judul"`
	Slug          string             `bson:"slug"`
	Deskripsi1    string             `bson:"deskripsi1"`
	Deskripsi2    string             `bson:"deskripsi2,omitempty"`
	Deskripsi3    string             `bson:"deskripsi3,omitempty"`
	KontenLengkap string             `bson:"konten_lengkap,omitempty"`
	Publish       bool               `bson:"publish"`
	Status        string             `bson:"status"`
	TanggalTerbit time.Time          `bson:"tanggal_terbit"`
	Kategori      string             `bson:"kategori"`
	WilayahID     string             `bson:"wilayah_id"`
	DaerahID      string             `bson:"daerah_id"`
	PenulisID     string             `bson:"penulis_id"`
	Media         []MediaBerita      `bson:"media,omitempty"`
	ViewCount     int64              `bson:"view_count"`
	CreatedAt     time.Time          `bson:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at"`
}

type MediaBerita struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	ImageURL  string             `bson:"image_url"`
	Deskripsi string             `bson:"deskripsi,omitempty"`
}
