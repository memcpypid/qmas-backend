package service

import (
	"order-service/internal/entity"

	"github.com/google/uuid"
)

type pembayaranService struct {
	repo PembayaranRepository
}

func NewPembayaranService(repo PembayaranRepository) PembayaranService {
	return &pembayaranService{repo: repo}
}

func (s *pembayaranService) GetByOrderID(orderID string) (*entity.Pembayaran, error) {
	return s.repo.GetByOrderID(orderID)
}

func (s *pembayaranService) CreatePembayaran(input CreatePembayaranInput) (*entity.Pembayaran, error) {
	p := &entity.Pembayaran{
		ID:               uuid.New(),
		OrderID:          input.OrderID,
		NomorInvoice:     input.NomorInvoice,
		Tipe:             input.Tipe,
		Status:           "PENDING",
		TotalPembayaran:  input.TotalPembayaran,
		JumlahPembayaran: input.JumlahPembayaran,
		JatuhTempo:       input.JatuhTempo,
	}
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *pembayaranService) BayarCicilan(pembayaranID string, input DetailBayarInput) error {
	pID, err := uuid.Parse(pembayaranID)
	if err != nil {
		return err
	}
	d := &entity.DetailPembayaran{
		ID:             uuid.New(),
		PembayaranID:   pID,
		Status:         "SUKSES",
		JumlahBayar:    input.JumlahBayar,
		DetailMetodeID: input.DetailMetodeID,
		BuktiBayar:     input.BuktiBayar,
		TanggalBayar:   input.TanggalBayar,
	}
	return s.repo.AddDetail(d)
}

func (s *pembayaranService) UpdateStatus(id, status string) error {
	return s.repo.UpdateStatus(id, status)
}
