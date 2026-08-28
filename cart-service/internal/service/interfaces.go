package service

import (
	"cart-service/internal/entity"

	"github.com/google/uuid"
)

type KeranjangRepository interface {
	GetByUser(userID, gudangID string) (*entity.Keranjang, error)
	GetAllByUser(userID string) ([]entity.Keranjang, error)
	GetItemByIDForUser(id, userID string) (*entity.KeranjangItem, error)
	CreateOrGet(userID, gudangID string) (*entity.Keranjang, error)
	FindItem(keranjangID, produkID uuid.UUID) (*entity.KeranjangItem, error)
	AddItem(keranjangID uuid.UUID, item *entity.KeranjangItem) error
	UpdateItem(id, userID string, quantity int, harga, subtotal float64) error
	RemoveItem(id, userID string) error
	ClearKeranjang(keranjangID string) error
	CountItemsByUser(userID string) (int64, error)
}

type KeranjangService interface {
	GetKeranjang(userID, gudangID string) (*entity.Keranjang, error)
	GetAllKeranjang(userID string) ([]entity.Keranjang, error)
	AddItem(userID, gudangID string, input KeranjangItemInput) error
	UpdateItem(id, userID string, quantity int) error
	RemoveItem(id, userID string) error
	ClearKeranjang(userID, gudangID string) error
	GetCountByUser(userID string) (int64, error)
}

type KeranjangItemInput struct {
	ProdukID uuid.UUID
	Quantity int
}
