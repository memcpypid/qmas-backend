package dto

import (
	"order-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type DetailMetodePembayaranResponse struct {
	ID        uuid.UUID `json:"id"`
	MetodeID  uuid.UUID `json:"metode_id"`
	Label     string    `json:"label"`
	Value     string    `json:"value"`
	IsPrimary bool      `json:"is_primary"`
	Url       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MetodePembayaranResponse struct {
	ID       uuid.UUID                        `json:"id"`
	Nama     string                           `json:"nama"`
	Tipe     string                           `json:"tipe"`
	IsActive bool                             `json:"is_active"`
	Details  []DetailMetodePembayaranResponse `json:"details"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DetailPembayaranResponse struct {
	ID             uuid.UUID `json:"id"`
	PembayaranID   uuid.UUID `json:"pembayaran_id"`
	Status         string    `json:"status"`
	JumlahBayar    float64   `json:"jumlah_bayar"`
	DetailMetodeID uuid.UUID `json:"detail_metode_pembayaran_id"`
	BuktiBayar     string    `json:"bukti_bayar,omitempty"`
	TanggalBayar   time.Time `json:"tanggal_bayar"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PembayaranResponse struct {
	ID      uuid.UUID `json:"id"`
	OrderID uuid.UUID `json:"order_id"`

	NomorInvoice     string     `json:"nomor_invoice"`
	Tipe             string     `json:"tipe"`
	Status           string     `json:"status"`
	TotalPembayaran  float64    `json:"total_bayar"`
	JumlahPembayaran float64    `json:"jumlah_bayar"`
	JatuhTempo       *time.Time `json:"jatuh_tempo,omitempty"`

	DetailBayar []DetailPembayaranResponse `json:"detail_bayar"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func FromDetailMetodePembayaran(d *entity.DetailMetodePembayaran) DetailMetodePembayaranResponse {
	return DetailMetodePembayaranResponse{
		ID:        d.ID,
		MetodeID:  d.MetodeID,
		Label:     d.Label,
		Value:     d.Value,
		IsPrimary: d.IsPrimary,
		Url:       d.Url,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func FromDetailMetodePembayaranList(list []entity.DetailMetodePembayaran) []DetailMetodePembayaranResponse {
	out := make([]DetailMetodePembayaranResponse, 0, len(list))
	for i := range list {
		out = append(out, FromDetailMetodePembayaran(&list[i]))
	}
	return out
}

func FromMetodePembayaran(m *entity.MetodePembayaran) MetodePembayaranResponse {
	return MetodePembayaranResponse{
		ID:        m.ID,
		Nama:      m.Nama,
		Tipe:      m.Tipe,
		IsActive:  m.IsActive,
		Details:   FromDetailMetodePembayaranList(m.Details),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func FromMetodePembayaranList(list []entity.MetodePembayaran) []MetodePembayaranResponse {
	out := make([]MetodePembayaranResponse, 0, len(list))
	for i := range list {
		out = append(out, FromMetodePembayaran(&list[i]))
	}
	return out
}

func FromDetailPembayaran(d *entity.DetailPembayaran) DetailPembayaranResponse {
	return DetailPembayaranResponse{
		ID:             d.ID,
		PembayaranID:   d.PembayaranID,
		Status:         d.Status,
		JumlahBayar:    d.JumlahBayar,
		DetailMetodeID: d.DetailMetodeID,
		BuktiBayar:     d.BuktiBayar,
		TanggalBayar:   d.TanggalBayar,
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
	}
}

func FromDetailPembayaranList(list []entity.DetailPembayaran) []DetailPembayaranResponse {
	out := make([]DetailPembayaranResponse, 0, len(list))
	for i := range list {
		out = append(out, FromDetailPembayaran(&list[i]))
	}
	return out
}

func FromPembayaran(p *entity.Pembayaran) PembayaranResponse {
	return PembayaranResponse{
		ID:               p.ID,
		OrderID:          p.OrderID,
		NomorInvoice:     p.NomorInvoice,
		Tipe:             p.Tipe,
		Status:           p.Status,
		TotalPembayaran:  p.TotalPembayaran,
		JumlahPembayaran: p.JumlahPembayaran,
		JatuhTempo:       p.JatuhTempo,
		DetailBayar:      FromDetailPembayaranList(p.DetailBayar),
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
	}
}

func FromPembayaranList(list []entity.Pembayaran) []PembayaranResponse {
	out := make([]PembayaranResponse, 0, len(list))
	for i := range list {
		out = append(out, FromPembayaran(&list[i]))
	}
	return out
}
