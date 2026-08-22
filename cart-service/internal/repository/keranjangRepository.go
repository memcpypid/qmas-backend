package repository

import (
	"cart-service/internal/entity"
	"cart-service/internal/service"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type keranjangRepository struct {
	db *gorm.DB
}

func NewKeranjangRepository(db *gorm.DB) service.KeranjangRepository {
	return &keranjangRepository{db: db}
}

func (r *keranjangRepository) GetByUser(userID, gudangID string) (*entity.Keranjang, error) {
	var k entity.Keranjang
	err := r.db.Preload("Items").Where("user_id = ? AND gudang_id = ?", userID, gudangID).First(&k).Error
	return &k, err
}

func (r *keranjangRepository) GetAllByUser(userID string) ([]entity.Keranjang, error) {
	var list []entity.Keranjang
	err := r.db.Preload("Items").Where("user_id = ?", userID).Find(&list).Error
	return list, err
}

func (r *keranjangRepository) GetItemByID(id string) (*entity.KeranjangItem, error) {
	var item entity.KeranjangItem
	err := r.db.First(&item, "id = ?", id).Error
	return &item, err
}

func (r *keranjangRepository) CreateOrGet(userID, gudangID string) (*entity.Keranjang, error) {
	var k entity.Keranjang
	err := r.db.Where("user_id = ? AND gudang_id = ?", userID, gudangID).First(&k).Error
	if err != nil {
		k = entity.Keranjang{
			ID:       uuid.New(),
			UserID:   uuid.MustParse(userID),
			GudangID: uuid.MustParse(gudangID),
		}
		err = r.db.Create(&k).Error
	}
	return &k, err
}

func (r *keranjangRepository) FindItem(keranjangID, produkID uuid.UUID) (*entity.KeranjangItem, error) {
	var item entity.KeranjangItem
	err := r.db.Where("keranjang_id = ? AND produk_id = ?", keranjangID, produkID).First(&item).Error
	return &item, err
}

func (r *keranjangRepository) AddItem(keranjangID uuid.UUID, item *entity.KeranjangItem) error {
	return r.db.Create(item).Error
}

func (r *keranjangRepository) UpdateItem(id string, quantity int, harga, subtotal float64) error {
	return r.db.Model(&entity.KeranjangItem{}).Where("id = ?", id).Updates(map[string]interface{}{
		"quantity": quantity, "harga": harga, "subtotal": subtotal,
	}).Error
}

func (r *keranjangRepository) RemoveItem(id string) error {
	return r.db.Delete(&entity.KeranjangItem{}, "id = ?", id).Error
}

func (r *keranjangRepository) ClearKeranjang(keranjangID string) error {
	return r.db.Delete(&entity.KeranjangItem{}, "keranjang_id = ?", keranjangID).Error
}

func (r *keranjangRepository) CountItemsByUser(userID string) (int64, error) {
	var total int64
	err := r.db.Model(&entity.KeranjangItem{}).
		Joins("JOIN keranjangs k ON keranjang_items.keranjang_id = k.id").
		Where("k.user_id = ?", userID).
		Count(&total).Error
	return total, err
}
