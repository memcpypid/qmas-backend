package repository

import (
	"gudang-service/internal/entity"
	"gudang-service/internal/service"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type gudangRepository struct {
	db *gorm.DB
}

func NewGudangRepository(db *gorm.DB) service.GudangRepository {
	return &gudangRepository{db: db}
}

func (r *gudangRepository) GetAll(limit, offset int, startDate, endDate string) ([]entity.Gudang, int64, error) {
	var list []entity.Gudang
	var total int64
	q := r.db.Preload("UserIDs").Model(&entity.Gudang{})
	if startDate != "" && endDate != "" {
		q = q.Where("created_at BETWEEN ? AND ?", startDate+" 00:00:00", endDate+" 23:59:59")
	}
	q.Count(&total)
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *gudangRepository) GetByID(id string) (*entity.Gudang, error) {
	var g entity.Gudang
	err := r.db.Preload("UserIDs").First(&g, "id = ?", id).Error
	return &g, err
}

func (r *gudangRepository) GetByUserID(userID string) (*entity.Gudang, error) {
	var g entity.Gudang
	err := r.db.
		Joins("JOIN gudang_users ON gudangs.id = gudang_users.gudang_id").
		Where("gudang_users.user_id = ?", userID).
		Preload("UserIDs").
		First(&g).Error
	return &g, err
}

func (r *gudangRepository) GetAllByUserID(userID string) ([]entity.Gudang, error) {
	var list []entity.Gudang
	err := r.db.Joins("JOIN gudang_users ON gudangs.id = gudang_users.gudang_id").
		Where("gudang_users.user_id = ?", userID).Preload("UserIDs").Find(&list).Error
	return list, err
}

func (r *gudangRepository) GetMutasiList(userID string) ([]entity.Gudang, error) {
	var list []entity.Gudang
	err := r.db.
		Joins("JOIN gudang_users ON gudangs.id = gudang_users.gudang_id").
		Where("gudang_users.user_id != ? AND aktif = ?", userID, true).
		Preload("UserIDs").
		Find(&list).Error
	return list, err
}

func (r *gudangRepository) GetByTipe(tipe string) ([]entity.Gudang, error) {
	var list []entity.Gudang
	err := r.db.Preload("UserIDs").Where("tipe = ? AND aktif = ?", tipe, true).Find(&list).Error
	return list, err
}

func (r *gudangRepository) GetPabrikReturn(userID string) ([]entity.Gudang, error) {
	var list []entity.Gudang
	err := r.db.
		Joins("JOIN gudang_users ON gudangs.id = gudang_users.gudang_id").
		Where("gudangs.tipe = ? AND gudang_users.user_id != ? AND gudangs.aktif = ?", "PABRIK", userID, true).
		Preload("UserIDs").
		Find(&list).Error
	return list, err
}

func (r *gudangRepository) Create(gudang *entity.Gudang, userIDs []string) error {
	tx := r.db.Begin()
	if err := tx.Create(gudang).Error; err != nil {
		tx.Rollback()
		return err
	}
	for _, uid := range userIDs {
		gu := entity.GudangUser{GudangID: gudang.ID, UserID: uuid.MustParse(uid)}
		if err := tx.Create(&gu).Error; err != nil {
			tx.Rollback()
			if strings.Contains(err.Error(), "uni_user_per_gudang") {
				return err
			}
			return err
		}
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return r.db.Preload("UserIDs").First(gudang, "id = ?", gudang.ID).Error
}

func (r *gudangRepository) Update(id string, input service.UpdateGudangInput) (*entity.Gudang, error) {
	tx := r.db.Begin()
	updateData := map[string]interface{}{
		"nama":       input.Nama,
		"alamat":     input.Alamat,
		"tipe":       input.Tipe,
		"aktif":      input.Aktif,
		"daerah_id":  uuid.MustParse(input.DaerahID),
		"wilayah_id": uuid.MustParse(input.WilayahID),
	}
	if err := tx.Model(&entity.Gudang{}).Where("id = ?", id).Updates(updateData).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Where("gudang_id = ?", id).Delete(&entity.GudangUser{}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	for _, uid := range input.UserIDs {
		gu := entity.GudangUser{GudangID: uuid.MustParse(id), UserID: uuid.MustParse(uid)}
		if err := tx.Create(&gu).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}
	tx.Commit()
	return r.GetByID(id)
}

func (r *gudangRepository) Delete(id string) error {
	tx := r.db.Begin()
	tx.Where("gudang_id = ?", id).Delete(&entity.GudangUser{})
	err := tx.Where("id = ?", id).Delete(&entity.Gudang{}).Error
	if err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}
