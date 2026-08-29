package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"mutasi-stok-service/internal/entity"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository                       { return &Repository{db: db} }
func (r *Repository) Create(m *entity.MutasiStok) error { return r.db.Create(m).Error }
func (r *Repository) Delete(id uuid.UUID) error {
	return r.db.Unscoped().Delete(&entity.MutasiStok{}, "id = ?", id).Error
}
func (r *Repository) ByID(id string) (*entity.MutasiStok, error) {
	var m entity.MutasiStok
	err := r.db.First(&m, "id = ?", id).Error
	return &m, err
}
func (r *Repository) List(ids []string, incoming bool, date string) ([]entity.MutasiStok, error) {
	var out []entity.MutasiStok
	column := "gudang_asal_id"
	if incoming {
		column = "gudang_tujuan_id"
	}
	err := r.db.Where(column+" IN ? AND DATE(tanggal) = ?", ids, date).Order("created_at DESC").Find(&out).Error
	return out, err
}
func (r *Repository) Transition(id uuid.UUID, from, to string, actor *uuid.UUID) error {
	updates := map[string]any{"status": to}
	if actor != nil {
		updates["user_verifikator_id"] = *actor
	}
	res := r.db.Model(&entity.MutasiStok{}).Where("id = ? AND status = ?", id, from).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return gorm.ErrInvalidTransaction
	}
	return nil
}
