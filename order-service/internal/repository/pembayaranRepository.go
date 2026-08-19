package repository

import (
	"order-service/internal/entity"
	"order-service/internal/service"

	"gorm.io/gorm"
)

type pembayaranRepository struct {
	db *gorm.DB
}

func NewPembayaranRepository(db *gorm.DB) service.PembayaranRepository {
	return &pembayaranRepository{db: db}
}

func (r *pembayaranRepository) GetByOrderID(orderID string) (*entity.Pembayaran, error) {
	var p entity.Pembayaran
	err := r.db.Preload("DetailBayar").First(&p, "order_id = ?", orderID).Error
	return &p, err
}

func (r *pembayaranRepository) Create(p *entity.Pembayaran) error {
	return r.db.Create(p).Error
}

func (r *pembayaranRepository) UpdateStatus(id, status string) error {
	return r.db.Model(&entity.Pembayaran{}).Where("id = ?", id).Update("status", status).Error
}

func (r *pembayaranRepository) AddDetail(d *entity.DetailPembayaran) error {
	return r.db.Create(d).Error
}
