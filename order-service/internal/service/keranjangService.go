package service

import (
	"order-service/internal/entity"

	"github.com/google/uuid"
)

type keranjangService struct {
	repo KeranjangRepository
}

func NewKeranjangService(repo KeranjangRepository) KeranjangService {
	return &keranjangService{repo: repo}
}

func (s *keranjangService) GetKeranjang(userID, gudangID string) (*entity.Keranjang, error) {
	return s.repo.GetByUser(userID, gudangID)
}

func (s *keranjangService) AddItem(userID, gudangID string, input KeranjangItemInput) error {
	k, err := s.repo.CreateOrGet(userID, gudangID)
	if err != nil {
		return err
	}
	subtotal := float64(input.Quantity) * input.Harga
	item := &entity.KeranjangItem{
		ID:          uuid.New(),
		KeranjangID: k.ID,
		ProdukID:    input.ProdukID,
		Quantity:    input.Quantity,
		Harga:       input.Harga,
		Subtotal:    subtotal,
	}
	return s.repo.AddItem(k.ID, item)
}

func (s *keranjangService) UpdateItem(id string, quantity int) error {
	item, err := s.repo.GetItemByID(id)
	if err != nil {
		return err
	}
	subtotal := float64(quantity) * item.Harga
	return s.repo.UpdateItem(id, quantity, item.Harga, subtotal)
}

func (s *keranjangService) RemoveItem(id string) error {
	return s.repo.RemoveItem(id)
}

func (s *keranjangService) ClearKeranjang(userID, gudangID string) error {
	k, err := s.repo.GetByUser(userID, gudangID)
	if err != nil {
		return err
	}
	return s.repo.ClearKeranjang(k.ID.String())
}

func (s *keranjangService) GetCountByUser(userID string) (int64, error) {
	return s.repo.CountItemsByUser(userID)
}
