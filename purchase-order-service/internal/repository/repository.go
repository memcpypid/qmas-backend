package repository

import (
	"purchase-order-service/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(po *entity.PurchaseOrder, actor uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(po).Error; err != nil {
			return err
		}
		return tx.Create(&entity.StatusHistory{ID: uuid.New(), PurchaseOrderID: po.ID, ToStatus: po.Status, ActorID: actor, Catatan: "PO dibuat"}).Error
	})
}
func (r *Repository) ByID(id string) (*entity.PurchaseOrder, error) {
	var po entity.PurchaseOrder
	err := r.db.Preload("Items").Preload("Histories", func(db *gorm.DB) *gorm.DB { return db.Order("created_at ASC") }).First(&po, "id = ?", id).Error
	return &po, err
}
func (r *Repository) List(gudangID string, limit, offset int) ([]entity.PurchaseOrder, int64, error) {
	return r.ListMany([]string{gudangID}, limit, offset)
}
func (r *Repository) ListMany(gudangIDs []string, limit, offset int) ([]entity.PurchaseOrder, int64, error) {
	var list []entity.PurchaseOrder
	var total int64
	q := r.db.Model(&entity.PurchaseOrder{})
	if len(gudangIDs) > 0 {
		q = q.Where("gudang_peminta_id IN ? OR gudang_pemasok_id IN ?", gudangIDs, gudangIDs)
	}
	q.Count(&total)
	err := q.Preload("Items").Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}
func (r *Repository) Update(po *entity.PurchaseOrder, items []entity.PurchaseOrderItem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(po).Updates(map[string]any{
			"nomor_po": po.NomorPO, "nomor_faktur": po.NomorFaktur, "catatan": po.Catatan,
			"mou": po.MOU, "keterangan": po.Keterangan, "tanggal_jatuh_tempo": po.TanggalJatuhTempo,
		}).Error; err != nil {
			return err
		}
		if items == nil {
			return nil
		}
		if err := tx.Where("purchase_order_id = ?", po.ID).Delete(&entity.PurchaseOrderItem{}).Error; err != nil {
			return err
		}
		if len(items) > 0 {
			return tx.Create(&items).Error
		}
		return nil
	})
}
func (r *Repository) UpdateProcess(po *entity.PurchaseOrder, actor uuid.UUID, items []entity.PurchaseOrderItem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(po).Where("status = ?", entity.StatusDiajukan).Updates(map[string]any{
			"status": entity.StatusDisetujui, "approved_by_id": actor, "mou": po.MOU,
			"catatan": po.Catatan, "keterangan": po.Keterangan, "tanggal_jatuh_tempo": po.TanggalJatuhTempo,
		})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return gorm.ErrInvalidTransaction
		}
		for i := range items {
			if err := tx.Model(&entity.PurchaseOrderItem{}).Where("id = ? AND purchase_order_id = ?", items[i].ID, po.ID).
				Updates(map[string]any{"diskon": items[i].Diskon, "total_harga": items[i].TotalHarga}).Error; err != nil {
				return err
			}
		}
		return tx.Create(&entity.StatusHistory{ID: uuid.New(), PurchaseOrderID: po.ID, FromStatus: entity.StatusDiajukan, ToStatus: entity.StatusDisetujui, ActorID: actor, Catatan: "PO diproses"}).Error
	})
}
func (r *Repository) UpdatePrices(poID uuid.UUID, items []entity.PurchaseOrderItem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			res := tx.Model(&entity.PurchaseOrderItem{}).Where("id = ? AND purchase_order_id = ?", item.ID, poID).
				Updates(map[string]any{"harga_satuan": item.HargaSatuan, "jumlah": item.Jumlah, "diskon": item.Diskon, "total_harga": item.TotalHarga})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return gorm.ErrRecordNotFound
			}
		}
		return nil
	})
}
func (r *Repository) Transition(id uuid.UUID, from, to entity.Status, actor uuid.UUID, note string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{"status": to}
		if to == entity.StatusDisetujui {
			updates["approved_by_id"] = actor
		}
		res := tx.Model(&entity.PurchaseOrder{}).Where("id = ? AND status = ?", id, from).Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return gorm.ErrInvalidTransaction
		}
		return tx.Create(&entity.StatusHistory{ID: uuid.New(), PurchaseOrderID: id, FromStatus: from, ToStatus: to, ActorID: actor, Catatan: note}).Error
	})
}
