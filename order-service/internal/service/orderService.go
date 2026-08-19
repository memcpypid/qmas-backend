package service

import (
	"context"
	"fmt"
	"order-service/internal/config"
	"order-service/internal/entity"
	stokproto "order-service/stok-service/proto"
	"time"

	"github.com/google/uuid"
)

type orderService struct {
	repo OrderRepository
}

func NewOrderService(repo OrderRepository) OrderService {
	return &orderService{repo: repo}
}

func (s *orderService) GetAll(userID string, limit, offset int) ([]entity.Order, int64, error) {
	return s.repo.GetAll(userID, limit, offset)
}

func (s *orderService) GetByID(id string) (*entity.Order, error) {
	return s.repo.GetByID(id)
}

func (s *orderService) CreateOrder(input CreateOrderInput) (*entity.Order, error) {
	var totalHarga float64
	var items []entity.OrderItem
	tanggal := time.Now().Format("2006-01-02")

	for _, it := range input.Items {
		subtotal := float64(it.Jumlah) * it.Harga
		totalHarga += subtotal
		items = append(items, entity.OrderItem{
			ID:       uuid.New(),
			ProdukID: it.ProdukID,
			GudangID: it.GudangID,
			Jumlah:   it.Jumlah,
			Harga:    it.Harga,
		})
	}

	order := &entity.Order{
		ID:          uuid.New(),
		DataUserID:  input.DataUserID,
		AlamatID:    input.AlamatID,
		NomorFaktur: input.NomorFaktur,
		TotalHarga:  totalHarga,
		Status:      "PENDING",
		OrderItems:  items,
	}
	if err := s.repo.Create(order); err != nil {
		return nil, err
	}

	// Deduct stock for each item via StokService gRPC
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, it := range input.Items {
		req := &stokproto.TransaksiStokRequest{
			GudangId:  it.GudangID.String(),
			ProdukId:  it.ProdukID.String(),
			Tanggal:   tanggal,
			Jenis:     stokproto.JenisTransaksi_PENJUALAN,
			Jumlah:    int32(it.Jumlah),
			Keterangan: fmt.Sprintf("Order %s", order.NomorFaktur),
		}
		if resp, err := config.StokGRPCClient.TransaksiStok(ctx, req); err != nil || !resp.Success {
			errMsg := "transaksi stok gagal"
			if err != nil {
				errMsg = err.Error()
			} else if resp != nil {
				errMsg = resp.Message
			}
			// Status order jadi FAILED jika stok tidak cukup
			s.repo.UpdateStatus(order.ID.String(), "FAILED")
			return nil, fmt.Errorf("gagal memotong stok: %s", errMsg)
		}
	}

	return order, nil
}

func (s *orderService) UpdateStatus(id, status string) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *orderService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *orderService) GetAlamat(id string) (*entity.AlamatUser, error) {
	return s.repo.GetAlamat(id)
}

func (s *orderService) GetAlamatByUser(userDataID string) ([]entity.AlamatUser, error) {
	return s.repo.GetAlamatByUser(userDataID)
}

func (s *orderService) CreateAlamat(input CreateAlamatInput) (*entity.AlamatUser, error) {
	alamat := &entity.AlamatUser{
		ID:         uuid.New(),
		UserDataID: input.UserDataID,
		Label:      input.Label,
		Detail:     input.Detail,
		IsDefault:  input.IsDefault,
		DaerahID:   input.DaerahID,
		WilayahID:  input.WilayahID,
		Latitude:   input.Latitude,
		Longitude:  input.Longitude,
		FotoAlamat: input.FotoAlamat,
	}
	if err := s.repo.CreateAlamat(alamat); err != nil {
		return nil, err
	}
	return alamat, nil
}

func (s *orderService) UpdateAlamat(id string, input CreateAlamatInput) error {
	alamat := &entity.AlamatUser{
		Label:      input.Label,
		Detail:     input.Detail,
		IsDefault:  input.IsDefault,
		DaerahID:   input.DaerahID,
		WilayahID:  input.WilayahID,
		Latitude:   input.Latitude,
		Longitude:  input.Longitude,
		FotoAlamat: input.FotoAlamat,
	}
	return s.repo.UpdateAlamat(id, alamat)
}

func (s *orderService) DeleteAlamat(id string) error {
	return s.repo.DeleteAlamat(id)
}

func (s *orderService) GetOrdersByUser(userID string, limit, offset int) ([]entity.Order, int64, error) {
	return s.repo.GetByEcommerceUserID(userID, limit, offset)
}

func (s *orderService) GetOrdersByGudangAdmin(userID string, limit, offset int) ([]entity.Order, int64, error) {
	return s.repo.GetByAdminUserID(userID, limit, offset)
}

func (s *orderService) CountOrdersByUser(userID string) (int64, error) {
	return s.repo.CountByEcommerceUserID(userID)
}

func (s *orderService) UpdateHargaItems(orderID string, items []UpdateHargaItemInput) error {
	for _, item := range items {
		if err := s.repo.UpdateOrderItemPrice(item.ItemID, item.Harga); err != nil {
			return err
		}
	}
	return nil
}
