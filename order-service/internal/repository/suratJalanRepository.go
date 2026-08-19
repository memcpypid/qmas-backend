package repository

import (
	"order-service/internal/entity"
	"order-service/internal/service"

	"gorm.io/gorm"
)

type suratJalanRepository struct{ db *gorm.DB }

func NewSuratJalanRepository(db *gorm.DB) service.SuratJalanRepository {
	return &suratJalanRepository{db: db}
}

func (r *suratJalanRepository) GetAll(limit, offset int) ([]entity.SuratJalan, int64, error) {
	var list []entity.SuratJalan
	var total int64
	r.db.Model(&entity.SuratJalan{}).Count(&total)
	err := r.db.Preload("Items").Limit(limit).Offset(offset).Order("created_at DESC").Find(&list).Error
	return list, total, err
}

func (r *suratJalanRepository) GetByID(id string) (*entity.SuratJalan, error) {
	var sj entity.SuratJalan
	err := r.db.Preload("Items").First(&sj, "id = ?", id).Error
	return &sj, err
}

func (r *suratJalanRepository) GetByPOID(poID string) ([]entity.SuratJalan, error) {
	var list []entity.SuratJalan
	err := r.db.Preload("Items").Where("po_id = ?", poID).Find(&list).Error
	return list, err
}

func (r *suratJalanRepository) Create(sj *entity.SuratJalan) error {
	return r.db.Create(sj).Error
}

func (r *suratJalanRepository) Update(sj *entity.SuratJalan) error {
	return r.db.Session(&gorm.Session{FullSaveAssociations: true}).Save(sj).Error
}

func (r *suratJalanRepository) GetByUser(userID string) ([]entity.SuratJalan, error) {
	var list []entity.SuratJalan
	err := r.db.Preload("Items").Where("dibuat_oleh_id = ?", userID).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *suratJalanRepository) Delete(id string) error {
	return r.db.Delete(&entity.SuratJalan{}, "id = ?", id).Error
}
