package repository

import (
	"order-service/internal/entity"
	"order-service/internal/service"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) service.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) GetAll(userID string, limit, offset int) ([]entity.Order, int64, error) {
	var list []entity.Order
	var total int64
	q := r.db.Model(&entity.Order{}).Preload("OrderItems").Preload("Pembayaran")
	if userID != "" {
		q = q.Where("data_user_id = ?", userID)
	}
	q.Count(&total)
	err := q.Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *orderRepository) GetByID(id string) (*entity.Order, error) {
	var o entity.Order
	err := r.db.Preload("OrderItems").Preload("Pembayaran.DetailBayar").First(&o, "id = ?", id).Error
	return &o, err
}

func (r *orderRepository) GetByNomorFaktur(nomorFaktur string) (*entity.Order, error) {
	var o entity.Order
	err := r.db.Preload("OrderItems").Preload("Pembayaran.DetailBayar").
		First(&o, "nomor_faktur = ?", nomorFaktur).Error
	return &o, err
}

func (r *orderRepository) Create(order *entity.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) GetByEcommerceUserID(userID string, limit, offset int) ([]entity.Order, int64, error) {
	var list []entity.Order
	var total int64
	q := r.db.Model(&entity.Order{}).
		Joins("JOIN data_user_ecommerces due ON orders.data_user_id = due.id").
		Where("due.user_id = ?", userID).
		Preload("OrderItems").Preload("Pembayaran")
	q.Count(&total)
	err := q.Order("orders.created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *orderRepository) IsOwnedByUser(orderID, userID string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Order{}).
		Joins("JOIN data_user_ecommerces due ON orders.data_user_id = due.id").
		Where("orders.id = ? AND due.user_id = ?", orderID, userID).
		Count(&count).Error
	return count > 0, err
}

func (r *orderRepository) GetByAdminUserID(userID string, limit, offset int) ([]entity.Order, int64, error) {
	var list []entity.Order
	var total int64
	q := r.db.Model(&entity.Order{}).
		Joins("JOIN order_items oi ON orders.id = oi.order_id").
		Joins("JOIN gudang_users gu ON oi.gudang_id = gu.gudang_id").
		Where("gu.user_id = ?", userID).
		Preload("OrderItems").Preload("Pembayaran").
		Distinct("orders.id")
	q.Count(&total)
	err := q.Order("orders.created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *orderRepository) CountByEcommerceUserID(userID string) (int64, error) {
	var total int64
	err := r.db.Model(&entity.Order{}).
		Joins("JOIN data_user_ecommerces due ON orders.data_user_id = due.id").
		Where("due.user_id = ?", userID).
		Count(&total).Error
	return total, err
}

func (r *orderRepository) UpdateOrderItemPrice(itemID string, harga float64) error {
	return r.db.Model(&entity.OrderItem{}).Where("id = ?", itemID).
		Updates(map[string]interface{}{"harga": harga}).Error
}

func (r *orderRepository) RecalculateTotalHarga(orderID string) error {
	var total float64
	if err := r.db.Model(&entity.OrderItem{}).
		Where("order_id = ?", orderID).
		Select("COALESCE(SUM(jumlah * harga), 0)").Scan(&total).Error; err != nil {
		return err
	}
	return r.db.Model(&entity.Order{}).Where("id = ?", orderID).Update("total_harga", total).Error
}

func (r *orderRepository) UpdateStatus(id, status string) error {
	return r.db.Model(&entity.Order{}).Where("id = ?", id).Update("status", status).Error
}

func (r *orderRepository) Delete(id string) error {
	return r.db.Delete(&entity.Order{}, "id = ?", id).Error
}

func (r *orderRepository) GetAlamat(id string) (*entity.AlamatUser, error) {
	var a entity.AlamatUser
	err := r.db.First(&a, "id = ?", id).Error
	return &a, err
}

func (r *orderRepository) GetAlamatByUser(userDataID string) ([]entity.AlamatUser, error) {
	var list []entity.AlamatUser
	err := r.db.Where("user_data_id = ?", userDataID).Find(&list).Error
	return list, err
}

func (r *orderRepository) CreateAlamat(a *entity.AlamatUser) error {
	return r.db.Create(a).Error
}

func (r *orderRepository) UpdateAlamat(id string, a *entity.AlamatUser) error {
	return r.db.Model(&entity.AlamatUser{}).Where("id = ?", id).Updates(a).Error
}

func (r *orderRepository) DeleteAlamat(id string) error {
	return r.db.Delete(&entity.AlamatUser{}, "id = ?", id).Error
}

// ensure uuid import is used
var _ = uuid.New
