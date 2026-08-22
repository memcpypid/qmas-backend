package service

import (
	"cart-service/internal/config"
	"cart-service/internal/entity"
	"context"
	"errors"
	"fmt"
	"time"

	produkproto "cart-service/produk-service/proto"

	"github.com/google/uuid"
	"gorm.io/gorm"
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	produkResp, err := config.ProdukGRPCClient.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{
		ProdukId: []string{input.ProdukID.String()},
	})
	if err != nil {
		return fmt.Errorf("gagal memvalidasi harga produk: %w", err)
	}
	p, ok := produkResp.Produk[input.ProdukID.String()]
	if !ok {
		return errors.New("produk tidak ditemukan")
	}
	harga := p.Harga

	k, err := s.repo.CreateOrGet(userID, gudangID)
	if err != nil {
		return err
	}

	if existing, err := s.repo.FindItem(k.ID, input.ProdukID); err == nil {
		qty := existing.Quantity + input.Quantity
		subtotal := float64(qty) * harga
		return s.repo.UpdateItem(existing.ID.String(), qty, harga, subtotal)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	subtotal := float64(input.Quantity) * harga
	item := &entity.KeranjangItem{
		ID:          uuid.New(),
		KeranjangID: k.ID,
		ProdukID:    input.ProdukID,
		Quantity:    input.Quantity,
		Harga:       harga,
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
