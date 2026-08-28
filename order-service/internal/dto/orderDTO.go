package dto

import (
	"order-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type OrderItemResponse struct {
	ID         uuid.UUID `json:"id"`
	OrderID    uuid.UUID `json:"order_id"`
	ProdukID   uuid.UUID `json:"produk_id"`
	GudangID   uuid.UUID `json:"gudang_id"`
	Jumlah     int       `json:"jumlah"`
	Harga      float64   `json:"harga"`
	NamaProduk string    `json:"nama_produk"`
	KodeSKU    string    `json:"kode_sku"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type OrderResponse struct {
	ID          uuid.UUID           `json:"id"`
	DataUserID  uuid.UUID           `json:"user_id"`
	NomorFaktur string              `json:"nomor_faktur"`
	AlamatID    uuid.UUID           `json:"alamat_id"`
	TotalHarga  float64             `json:"total_harga"`
	Status      string              `json:"status"`
	OrderItems  []OrderItemResponse `json:"order_items"`
	Pembayaran  PembayaranResponse  `json:"pembayaran"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

type AlamatUserResponse struct {
	ID         uuid.UUID `json:"id"`
	UserDataID uuid.UUID `json:"user_data_id"`
	Label      string    `json:"label"`
	Detail     string    `json:"detail"`
	IsDefault  bool      `json:"is_default"`
	DaerahID   uuid.UUID `json:"daerah_id"`
	WilayahID  uuid.UUID `json:"wilayah_id"`
	Latitude   *float64  `json:"latitude,omitempty"`
	Longitude  *float64  `json:"longitude,omitempty"`
	FotoAlamat *string   `json:"foto_alamat,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func FromOrderItem(it *entity.OrderItem) OrderItemResponse {
	return OrderItemResponse{
		ID:         it.ID,
		OrderID:    it.OrderID,
		ProdukID:   it.ProdukID,
		GudangID:   it.GudangID,
		Jumlah:     it.Jumlah,
		Harga:      it.Harga,
		NamaProduk: it.NamaProduk,
		KodeSKU:    it.KodeSKU,
		CreatedAt:  it.CreatedAt,
		UpdatedAt:  it.UpdatedAt,
	}
}

func FromOrderItemList(list []entity.OrderItem) []OrderItemResponse {
	out := make([]OrderItemResponse, 0, len(list))
	for i := range list {
		out = append(out, FromOrderItem(&list[i]))
	}
	return out
}

func FromOrder(o *entity.Order) OrderResponse {
	return OrderResponse{
		ID:          o.ID,
		DataUserID:  o.DataUserID,
		NomorFaktur: o.NomorFaktur,
		AlamatID:    o.AlamatID,
		TotalHarga:  o.TotalHarga,
		Status:      o.Status,
		OrderItems:  FromOrderItemList(o.OrderItems),
		Pembayaran:  FromPembayaran(&o.Pembayaran),
		CreatedAt:   o.CreatedAt,
		UpdatedAt:   o.UpdatedAt,
	}
}

func FromOrderList(list []entity.Order) []OrderResponse {
	out := make([]OrderResponse, 0, len(list))
	for i := range list {
		out = append(out, FromOrder(&list[i]))
	}
	return out
}

func FromAlamatUser(a *entity.AlamatUser) AlamatUserResponse {
	return AlamatUserResponse{
		ID:         a.ID,
		UserDataID: a.UserDataID,
		Label:      a.Label,
		Detail:     a.Detail,
		IsDefault:  a.IsDefault,
		DaerahID:   a.DaerahID,
		WilayahID:  a.WilayahID,
		Latitude:   a.Latitude,
		Longitude:  a.Longitude,
		FotoAlamat: a.FotoAlamat,
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
	}
}

func FromAlamatUserList(list []entity.AlamatUser) []AlamatUserResponse {
	out := make([]AlamatUserResponse, 0, len(list))
	for i := range list {
		out = append(out, FromAlamatUser(&list[i]))
	}
	return out
}
