package dto

import (
	"cart-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type KeranjangResponse struct {
	ID        uuid.UUID               `json:"id"`
	UserID    uuid.UUID               `json:"user_id"`
	GudangID  uuid.UUID               `json:"gudang_id"`
	Items     []KeranjangItemResponse `json:"items"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`
}

type KeranjangItemResponse struct {
	ID          uuid.UUID `json:"id"`
	KeranjangID uuid.UUID `json:"keranjang_id"`
	ProdukID    uuid.UUID `json:"produk_id"`
	Quantity    int       `json:"quantity"`
	Harga       float64   `json:"harga"`
	Subtotal    float64   `json:"subtotal"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func FromKeranjang(k *entity.Keranjang) KeranjangResponse {
	items := make([]KeranjangItemResponse, 0, len(k.Items))
	for _, it := range k.Items {
		items = append(items, KeranjangItemResponse{
			ID:          it.ID,
			KeranjangID: it.KeranjangID,
			ProdukID:    it.ProdukID,
			Quantity:    it.Quantity,
			Harga:       it.Harga,
			Subtotal:    it.Subtotal,
			CreatedAt:   it.CreatedAt,
			UpdatedAt:   it.UpdatedAt,
		})
	}
	return KeranjangResponse{
		ID:        k.ID,
		UserID:    k.UserID,
		GudangID:  k.GudangID,
		Items:     items,
		CreatedAt: k.CreatedAt,
		UpdatedAt: k.UpdatedAt,
	}
}

func FromKeranjangList(list []entity.Keranjang) []KeranjangResponse {
	out := make([]KeranjangResponse, 0, len(list))
	for i := range list {
		out = append(out, FromKeranjang(&list[i]))
	}
	return out
}
