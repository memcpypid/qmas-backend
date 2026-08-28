package service

import (
	"bytes"
	"cart-service/internal/config"
	"cart-service/internal/entity"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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

func (s *keranjangService) GetAllKeranjang(userID string) ([]entity.Keranjang, error) {
	list, err := s.repo.GetAllByUser(userID)
	if err != nil {
		return nil, err
	}
	out := list[:0]
	for _, k := range list {
		if len(k.Items) > 0 {
			out = append(out, k)
		}
	}
	return out, nil
}

func (s *keranjangService) fetchHargaProduk(produkID string) (float64, error) {
	if config.CommProtocol == "http" {
		url := fmt.Sprintf("%s/internal/produk/by-ids", config.HTTPProdukURL)
		body, _ := json.Marshal(map[string][]string{"ids": {produkID}})
		resp, err := (&http.Client{Timeout: 5 * time.Second}).Post(url, "application/json", bytes.NewReader(body))
		if err != nil {
			return 0, fmt.Errorf("gagal memvalidasi harga produk: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(resp.Body)
			return 0, fmt.Errorf("produk service error: %s", string(b))
		}
		var result struct {
			Data map[string]struct {
				Harga float64 `json:"harga"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return 0, fmt.Errorf("decode produk error: %w", err)
		}
		p, ok := result.Data[produkID]
		if !ok {
			return 0, errors.New("produk tidak ditemukan")
		}
		return p.Harga, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	produkResp, err := config.ProdukGRPCClient.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{ProdukId: []string{produkID}})
	if err != nil {
		return 0, fmt.Errorf("gagal memvalidasi harga produk: %w", err)
	}
	p, ok := produkResp.Produk[produkID]
	if !ok {
		return 0, errors.New("produk tidak ditemukan")
	}
	return p.Harga, nil
}

func (s *keranjangService) AddItem(userID, gudangID string, input KeranjangItemInput) error {
	harga, err := s.fetchHargaProduk(input.ProdukID.String())
	if err != nil {
		return err
	}

	k, err := s.repo.CreateOrGet(userID, gudangID)
	if err != nil {
		return err
	}

	if existing, err := s.repo.FindItem(k.ID, input.ProdukID); err == nil {
		qty := existing.Quantity + input.Quantity
		subtotal := float64(qty) * harga
		return s.repo.UpdateItem(existing.ID.String(), userID, qty, harga, subtotal)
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

func (s *keranjangService) UpdateItem(id, userID string, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity harus lebih dari 0")
	}
	item, err := s.repo.GetItemByIDForUser(id, userID)
	if err != nil {
		return err
	}
	subtotal := float64(quantity) * item.Harga
	return s.repo.UpdateItem(id, userID, quantity, item.Harga, subtotal)
}

func (s *keranjangService) RemoveItem(id, userID string) error {
	return s.repo.RemoveItem(id, userID)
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
