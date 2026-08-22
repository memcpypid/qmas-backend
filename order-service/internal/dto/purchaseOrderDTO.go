package dto

import (
	"order-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type PurchaseOrderItemResponse struct {
	ID              uuid.UUID `json:"id"`
	PurchaseOrderID uuid.UUID `json:"purchase_order_id"`
	ProdukID        uuid.UUID `json:"produk_id"`
	Jumlah          int       `json:"jumlah"`
	HargaSatuan     float64   `json:"harga_satuan"`
	TotalHarga      float64   `json:"total_harga"`
	Diskon          *int      `json:"diskon,omitempty"`
}

type PurchaseOrderResponse struct {
	ID                uuid.UUID                   `json:"id"`
	NomorPO           string                      `json:"nomor_po"`
	NomorFaktur       string                      `json:"nomor_faktur"`
	GudangAsalID      uuid.UUID                   `json:"gudang_asal_id"`
	GudangTujuanID    uuid.UUID                   `json:"gudang_tujuan_id"`
	CreatedByID       uuid.UUID                   `json:"created_by_id"`
	VerifiedByID      *uuid.UUID                  `json:"verified_by_id,omitempty"`
	Items             []PurchaseOrderItemResponse `json:"items"`
	Tanggal           time.Time                   `json:"tanggal"`
	Status            string                      `json:"status"`
	Catatan           string                      `json:"catatan"`
	TanggalJatuhTempo *time.Time                  `json:"tanggal_jatuh_tempo,omitempty"`
	MOU               string                      `json:"mou"`
	Keterangan        string                      `json:"keterangan"`
	CreatedAt         time.Time                   `json:"created_at"`
	UpdatedAt         time.Time                   `json:"updated_at"`
}

type SuratJalanItemResponse struct {
	ID           uuid.UUID `json:"id"`
	SuratJalanID uuid.UUID `json:"surat_jalan_id"`
	ProdukID     uuid.UUID `json:"produk_id"`
	Jumlah       int       `json:"jumlah"`
	Satuan       string    `json:"satuan"`
	Keterangan   string    `json:"keterangan"`
}

type SuratJalanResponse struct {
	ID               uuid.UUID                `json:"id"`
	NomorSurat       string                   `json:"nomor_surat"`
	Tanggal          time.Time                `json:"tanggal"`
	POID             uuid.UUID                `json:"po_id"`
	Customer         string                   `json:"customer"`
	Alamat           string                   `json:"alamat"`
	Telepon          string                   `json:"telepon"`
	DibuatOlehID     uuid.UUID                `json:"dibuat_oleh_id"`
	Keuangan         *string                  `json:"keuangan,omitempty"`
	Logistik         *string                  `json:"logistik,omitempty"`
	Driver           *string                  `json:"driver,omitempty"`
	CustomerPenerima *string                  `json:"customer_penerima,omitempty"`
	Items            []SuratJalanItemResponse `json:"items"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
}

func FromPurchaseOrderItem(it *entity.PurchaseOrderItem) PurchaseOrderItemResponse {
	return PurchaseOrderItemResponse{
		ID:              it.ID,
		PurchaseOrderID: it.PurchaseOrderID,
		ProdukID:        it.ProdukID,
		Jumlah:          it.Jumlah,
		HargaSatuan:     it.HargaSatuan,
		TotalHarga:      it.TotalHarga,
		Diskon:          it.Diskon,
	}
}

func FromPurchaseOrderItemList(list []entity.PurchaseOrderItem) []PurchaseOrderItemResponse {
	out := make([]PurchaseOrderItemResponse, 0, len(list))
	for i := range list {
		out = append(out, FromPurchaseOrderItem(&list[i]))
	}
	return out
}

func FromPurchaseOrder(po *entity.PurchaseOrder) PurchaseOrderResponse {
	return PurchaseOrderResponse{
		ID:                po.ID,
		NomorPO:           po.NomorPO,
		NomorFaktur:       po.NomorFaktur,
		GudangAsalID:      po.GudangAsalID,
		GudangTujuanID:    po.GudangTujuanID,
		CreatedByID:       po.CreatedByID,
		VerifiedByID:      po.VerifiedByID,
		Items:             FromPurchaseOrderItemList(po.Items),
		Tanggal:           po.Tanggal,
		Status:            po.Status,
		Catatan:           po.Catatan,
		TanggalJatuhTempo: po.TanggalJatuhTempo,
		MOU:               po.MOU,
		Keterangan:        po.Keterangan,
		CreatedAt:         po.CreatedAt,
		UpdatedAt:         po.UpdatedAt,
	}
}

func FromPurchaseOrderList(list []entity.PurchaseOrder) []PurchaseOrderResponse {
	out := make([]PurchaseOrderResponse, 0, len(list))
	for i := range list {
		out = append(out, FromPurchaseOrder(&list[i]))
	}
	return out
}

func FromSuratJalanItem(it *entity.SuratJalanItem) SuratJalanItemResponse {
	return SuratJalanItemResponse{
		ID:           it.ID,
		SuratJalanID: it.SuratJalanID,
		ProdukID:     it.ProdukID,
		Jumlah:       it.Jumlah,
		Satuan:       it.Satuan,
		Keterangan:   it.Keterangan,
	}
}

func FromSuratJalanItemList(list []entity.SuratJalanItem) []SuratJalanItemResponse {
	out := make([]SuratJalanItemResponse, 0, len(list))
	for i := range list {
		out = append(out, FromSuratJalanItem(&list[i]))
	}
	return out
}

func FromSuratJalan(sj *entity.SuratJalan) SuratJalanResponse {
	return SuratJalanResponse{
		ID:               sj.ID,
		NomorSurat:       sj.NomorSurat,
		Tanggal:          sj.Tanggal,
		POID:             sj.POID,
		Customer:         sj.Customer,
		Alamat:           sj.Alamat,
		Telepon:          sj.Telepon,
		DibuatOlehID:     sj.DibuatOlehID,
		Keuangan:         sj.Keuangan,
		Logistik:         sj.Logistik,
		Driver:           sj.Driver,
		CustomerPenerima: sj.CustomerPenerima,
		Items:            FromSuratJalanItemList(sj.Items),
		CreatedAt:        sj.CreatedAt,
		UpdatedAt:        sj.UpdatedAt,
	}
}

func FromSuratJalanList(list []entity.SuratJalan) []SuratJalanResponse {
	out := make([]SuratJalanResponse, 0, len(list))
	for i := range list {
		out = append(out, FromSuratJalan(&list[i]))
	}
	return out
}
