package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Berita struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Judul         string             `bson:"judul" json:"judul"`
	Slug          string             `bson:"slug" json:"slug"`
	Deskripsi1    string             `bson:"deskripsi1" json:"deskripsi1"`
	Deskripsi2    string             `bson:"deskripsi2,omitempty" json:"deskripsi2,omitempty"`
	Deskripsi3    string             `bson:"deskripsi3,omitempty" json:"deskripsi3,omitempty"`
	KontenLengkap string             `bson:"konten_lengkap,omitempty" json:"konten_lengkap,omitempty"`
	Publish       bool               `bson:"publish" json:"publish"`
	Status        string             `bson:"status" json:"status"`
	TanggalTerbit time.Time          `bson:"tanggal_terbit" json:"tanggal_terbit"`
	Kategori      string             `bson:"kategori" json:"kategori"`
	WilayahID     string             `bson:"wilayah_id" json:"wilayah_id"`
	DaerahID      string             `bson:"daerah_id" json:"daerah_id"`
	PenulisID     string             `bson:"penulis_id" json:"penulis_id"`
	Media         []MediaBerita      `bson:"media,omitempty" json:"media,omitempty"`
	ViewCount     int64              `bson:"view_count" json:"view_count"`
	CreatedAt     time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at" json:"updated_at"`
}

type MediaBerita struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ImageURL  string             `bson:"image_url" json:"image_url"`
	Deskripsi string             `bson:"deskripsi,omitempty" json:"deskripsi,omitempty"`
}
