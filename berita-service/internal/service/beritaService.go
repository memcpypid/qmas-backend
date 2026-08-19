package service

import (
	"berita-service/internal/entity"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type beritaService struct {
	repo BeritaRepository
}

func NewBeritaService(repo BeritaRepository) BeritaService {
	return &beritaService{repo: repo}
}

func (s *beritaService) GetAll(filter BeritaFilter) ([]entity.Berita, error) {
	return s.repo.GetAll(filter)
}

func (s *beritaService) GetByID(id string) (*entity.Berita, error) {
	return s.repo.GetByID(id)
}

func (s *beritaService) GetBySlug(slug string) (*entity.Berita, *[]entity.Berita, error) {
	b, err := s.repo.GetBySlug(slug)
	if err != nil {
		return nil, nil, err
	}
	related, err := s.repo.GetRelated(slug, b.Kategori)
	if err != nil {
		return nil, nil, err
	}
	return b, &related, nil
}

func (s *beritaService) Create(input CreateBeritaInput) (*entity.Berita, error) {
	var media []entity.MediaBerita
	for _, url := range input.MediaURLs {
		media = append(media, entity.MediaBerita{ID: primitive.NewObjectID(), ImageURL: url})
	}
	now := time.Now()
	b := &entity.Berita{
		ID:            primitive.NewObjectID(),
		Judul:         input.Judul,
		Slug:          input.Slug,
		Deskripsi1:    input.Deskripsi1,
		Deskripsi2:    input.Deskripsi2,
		Deskripsi3:    input.Deskripsi3,
		KontenLengkap: input.KontenLengkap,
		Publish:       input.Publish,
		Status:        input.Status,
		TanggalTerbit: input.TanggalTerbit,
		Kategori:      input.Kategori,
		WilayahID:     input.WilayahID,
		DaerahID:      input.DaerahID,
		PenulisID:     input.PenulisID,
		Media:         media,
		ViewCount:     0,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.repo.Create(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *beritaService) Update(id string, input UpdateBeritaInput) error {
	return s.repo.Update(id, input)
}

func (s *beritaService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *beritaService) DeleteMedia(beritaID, mediaID string) error {
	return s.repo.DeleteMedia(beritaID, mediaID)
}
