package service

import (
	"berita-service/internal/entity"
	"time"
)

type BeritaRepository interface {
	GetAll(filter BeritaFilter) ([]entity.Berita, error)
	GetByID(id string) (*entity.Berita, error)
	GetBySlug(slug string) (*entity.Berita, error)
	GetRelated(slug, kategori string) ([]entity.Berita, error)
	Create(b *entity.Berita) error
	Update(id string, input UpdateBeritaInput) error
	Delete(id string) error
	DeleteMedia(beritaID, mediaID string) error
}

type BeritaService interface {
	GetAll(filter BeritaFilter) ([]entity.Berita, error)
	GetByID(id string) (*entity.Berita, error)
	GetBySlug(slug string) (*entity.Berita, *[]entity.Berita, error)
	Create(input CreateBeritaInput) (*entity.Berita, error)
	Update(id string, input UpdateBeritaInput) error
	Delete(id string) error
	DeleteMedia(beritaID, mediaID string) error
}

type BeritaFilter struct {
	StartDate string
	EndDate   string
	Status    string
	Publish   string
	Kategori  string
}

type CreateBeritaInput struct {
	Judul         string
	Slug          string
	Deskripsi1    string
	Deskripsi2    string
	Deskripsi3    string
	KontenLengkap string
	Publish       bool
	Status        string
	TanggalTerbit time.Time
	Kategori      string
	WilayahID     string
	DaerahID      string
	PenulisID     string
	MediaURLs     []string
}

type UpdateBeritaInput struct {
	Judul         string
	Slug          string
	Deskripsi1    string
	Deskripsi2    string
	Deskripsi3    string
	KontenLengkap string
	Publish       bool
	Status        string
	TanggalTerbit time.Time
	Kategori      string
	WilayahID     string
	DaerahID      string
	MediaURLs     []string
}
