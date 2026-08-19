package repository

import (
	"order-service/internal/entity"
	"order-service/internal/service"

	"gorm.io/gorm"
)

type purchaseOrderRepository struct{ db *gorm.DB }

func NewPurchaseOrderRepository(db *gorm.DB) service.PurchaseOrderRepository {
	return &purchaseOrderRepository{db: db}
}

func (r *purchaseOrderRepository) GetAll(limit, offset int) ([]entity.PurchaseOrder, int64, error) {
	var list []entity.PurchaseOrder
	var total int64
	r.db.Model(&entity.PurchaseOrder{}).Count(&total)
	err := r.db.Preload("Items").Limit(limit).Offset(offset).Order("created_at DESC").Find(&list).Error
	return list, total, err
}

func (r *purchaseOrderRepository) GetByID(id string) (*entity.PurchaseOrder, error) {
	var po entity.PurchaseOrder
	err := r.db.Preload("Items").First(&po, "id = ?", id).Error
	return &po, err
}

func (r *purchaseOrderRepository) Create(po *entity.PurchaseOrder) error {
	return r.db.Create(po).Error
}

func (r *purchaseOrderRepository) Update(po *entity.PurchaseOrder) error {
	return r.db.Session(&gorm.Session{FullSaveAssociations: true}).Save(po).Error
}

func (r *purchaseOrderRepository) UpdateStatus(id, status string) error {
	return r.db.Model(&entity.PurchaseOrder{}).Where("id = ?", id).Update("status", status).Error
}

func (r *purchaseOrderRepository) UpdateFaktur(id, nomorFaktur string) error {
	return r.db.Model(&entity.PurchaseOrder{}).Where("id = ?", id).Update("nomor_faktur", nomorFaktur).Error
}

func (r *purchaseOrderRepository) UpdateStatusAndVerified(id, status, verifiedByID string) error {
	return r.db.Model(&entity.PurchaseOrder{}).Where("id = ?", id).
		Updates(map[string]interface{}{"status": status, "verified_by_id": verifiedByID}).Error
}

func (r *purchaseOrderRepository) GetByGudangIDs(gudangIDs []string) ([]entity.PurchaseOrder, error) {
	var list []entity.PurchaseOrder
	err := r.db.Preload("Items").
		Where("gudang_asal_id IN ? OR gudang_tujuan_id IN ?", gudangIDs, gudangIDs).
		Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *purchaseOrderRepository) ReplaceItems(poID string, items []entity.PurchaseOrderItem) error {
	tx := r.db.Begin()
	if err := tx.Where("purchase_order_id = ?", poID).Delete(&entity.PurchaseOrderItem{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if len(items) > 0 {
		if err := tx.Create(&items).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}

func (r *purchaseOrderRepository) UpdateItemHarga(itemID string, hargaSatuan float64, jumlah int, diskon int, totalHarga float64) error {
	return r.db.Model(&entity.PurchaseOrderItem{}).Where("id = ?", itemID).
		Updates(map[string]interface{}{
			"harga_satuan": hargaSatuan,
			"jumlah":       jumlah,
			"diskon":       diskon,
			"total_harga":  totalHarga,
		}).Error
}

func (r *purchaseOrderRepository) Delete(id string) error {
	return r.db.Delete(&entity.PurchaseOrder{}, "id = ?", id).Error
}
