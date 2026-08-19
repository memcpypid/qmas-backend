package repository

import (
	"order-service/internal/entity"
	"order-service/internal/service"

	"gorm.io/gorm"
)

type metodeRepository struct {
	db *gorm.DB
}

func NewMetodeRepository(db *gorm.DB) service.MetodeRepository {
	return &metodeRepository{db: db}
}

func (r *metodeRepository) GetAll() ([]entity.MetodePembayaran, error) {
	var list []entity.MetodePembayaran
	err := r.db.Preload("Details").Find(&list).Error
	return list, err
}

func (r *metodeRepository) GetByID(id string) (*entity.MetodePembayaran, error) {
	var m entity.MetodePembayaran
	err := r.db.Preload("Details").First(&m, "id = ?", id).Error
	return &m, err
}

func (r *metodeRepository) Create(m *entity.MetodePembayaran) error {
	return r.db.Create(m).Error
}

func (r *metodeRepository) Update(id string, m *entity.MetodePembayaran) error {
	return r.db.Model(&entity.MetodePembayaran{}).Where("id = ?", id).Updates(m).Error
}

func (r *metodeRepository) Delete(id string) error {
	return r.db.Delete(&entity.MetodePembayaran{}, "id = ?", id).Error
}

func (r *metodeRepository) GetAktif() ([]entity.MetodePembayaran, error) {
	var list []entity.MetodePembayaran
	err := r.db.Preload("Details").Where("is_active = ?", true).Find(&list).Error
	return list, err
}

func (r *metodeRepository) GetDetailsByMetodeID(metodeID string) ([]entity.DetailMetodePembayaran, error) {
	var list []entity.DetailMetodePembayaran
	err := r.db.Where("metode_id = ?", metodeID).Find(&list).Error
	return list, err
}

func (r *metodeRepository) CreateDetail(d *entity.DetailMetodePembayaran) error {
	return r.db.Create(d).Error
}

func (r *metodeRepository) UpdateDetail(id string, d *entity.DetailMetodePembayaran) error {
	return r.db.Model(&entity.DetailMetodePembayaran{}).Where("id = ?", id).Updates(d).Error
}

func (r *metodeRepository) DeleteDetail(id string) error {
	return r.db.Delete(&entity.DetailMetodePembayaran{}, "id = ?", id).Error
}
