package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"order-service/internal/config"
	"order-service/internal/entity"
	notifproto "order-service/notification-service/proto"
	produkproto "order-service/produk-service/proto"
	stokproto "order-service/stok-service/proto"
	"time"

	"github.com/google/uuid"
)

// notifSem limits concurrent fire-and-forget notification goroutines
// to prevent goroutine accumulation under high order throughput.
var notifSem = make(chan struct{}, 20)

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
	if existing, err := s.repo.GetByNomorFaktur(input.NomorFaktur); err == nil {
		if existing.Status == "FAILED" || existing.Status == "COMPENSATION_REQUIRED" {
			return nil, fmt.Errorf("percobaan order sebelumnya berstatus %s; gunakan idempotency key baru", existing.Status)
		}
		return existing, nil
	}
	produkIDs := make([]string, len(input.Items))
	for i, it := range input.Items {
		produkIDs[i] = it.ProdukID.String()
	}
	tanggal := time.Now().Format("2006-01-02")

	type localProduk struct {
		Harga   float64
		Nama    string
		KodeSKU string
	}
	produkMap := map[string]*localProduk{}

	if config.CommProtocol == "http" {
		if config.ProdukHTTP != nil {
			if m, err := config.ProdukHTTP.GetProdukByIDList(produkIDs); err == nil {
				for id, p := range m {
					produkMap[id] = &localProduk{Harga: float64(p.Harga), Nama: p.Nama, KodeSKU: p.KodeSku}
				}
			}
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if config.ProdukGRPCClient != nil {
			if produkResp, err := config.ProdukGRPCClient.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{ProdukId: produkIDs}); err == nil {
				for id, p := range produkResp.Produk {
					produkMap[id] = &localProduk{Harga: p.Harga, Nama: p.Nama, KodeSKU: p.KodeSku}
				}
			}
		}
	}
	if len(produkMap) == 0 {
		return nil, fmt.Errorf("gagal memvalidasi harga produk")
	}

	var totalHarga float64
	var items []entity.OrderItem
	for _, it := range input.Items {
		p, ok := produkMap[it.ProdukID.String()]
		if !ok {
			return nil, fmt.Errorf("produk %s tidak ditemukan", it.ProdukID.String())
		}
		subtotal := float64(it.Jumlah) * p.Harga
		totalHarga += subtotal
		items = append(items, entity.OrderItem{
			ID:         uuid.New(),
			ProdukID:   it.ProdukID,
			GudangID:   it.GudangID,
			Jumlah:     it.Jumlah,
			Harga:      p.Harga,
			NamaProduk: p.Nama,
			KodeSKU:    p.KodeSKU,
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

	// Synchronous saga: compensate every successful deduction if a later item fails.
	completed := make([]OrderItemInput, 0, len(input.Items))
	for index, it := range input.Items {
		operationKey := fmt.Sprintf("%s:item:%d", order.NomorFaktur, index)
		stokErr := s.transaksiStok(it, tanggal, "PENJUALAN", stokproto.JenisTransaksi_PENJUALAN, operationKey)
		if stokErr != nil {
			compensationFailed := false
			for i := len(completed) - 1; i >= 0; i-- {
				rollbackKey := fmt.Sprintf("%s:rollback:%d", order.NomorFaktur, i)
				if err := s.transaksiStok(completed[i], tanggal, "RETUR_KONSUMEN", stokproto.JenisTransaksi_RETUR_KONSUMEN, rollbackKey); err != nil {
					compensationFailed = true
				}
			}
			status := "FAILED"
			if compensationFailed {
				status = "COMPENSATION_REQUIRED"
			}
			s.repo.UpdateStatus(order.ID.String(), status)
			return nil, fmt.Errorf("gagal memotong stok: %s", stokErr.Error())
		}
		completed = append(completed, it)
	}

	// Throttle concurrent notification goroutines to max 20.
	// Non-blocking: if all slots are busy, skip the notification rather
	// than letting goroutines pile up under heavy benchmark load.
	select {
	case notifSem <- struct{}{}:
		go func() {
			defer func() { <-notifSem }()
			s.sendOrderNotification(order)
		}()
	default:
	}

	return order, nil
}

func (s *orderService) sendOrderNotification(order *entity.Order) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	title := "Order Berhasil Dibuat"
	body := fmt.Sprintf("Pesanan #%s senilai Rp%.0f sedang diproses.", order.NomorFaktur, order.TotalHarga)

	if config.CommProtocol == "http" && config.NotifHTTPURL != "" {
		payload, _ := json.Marshal(map[string]interface{}{
			"user_id":           order.DataUserID.String(),
			"user_type":         "ecommerce",
			"title":             title,
			"body":              body,
			"notification_type": "order_created",
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			config.NotifHTTPURL+"/internal/notification/send",
			bytes.NewReader(payload))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
			if err == nil {
				resp.Body.Close()
			}
		}
		return
	}

	if config.NotifGRPCClient != nil {
		_, _ = config.NotifGRPCClient.SendToUser(ctx, &notifproto.SendNotificationRequest{
			UserId:           order.DataUserID.String(),
			UserType:         "ecommerce",
			Title:            title,
			Body:             body,
			NotificationType: "order_created",
		})
	}
}

func (s *orderService) transaksiStok(it OrderItemInput, tanggal, httpJenis string, grpcJenis stokproto.JenisTransaksi, operationKey string) error {
	keterangan := "operation_key=" + operationKey
	if config.CommProtocol == "http" {
		if config.StokHTTP == nil {
			return errors.New("HTTP stok client belum terinisialisasi")
		}
		resp, err := config.StokHTTP.TransaksiStok(it.GudangID.String(), it.ProdukID.String(), tanggal, httpJenis, it.Jumlah, keterangan)
		if err != nil {
			return err
		}
		if !resp.Success {
			return errors.New(resp.Message)
		}
		return nil
	}
	if config.StokGRPCClient == nil {
		return errors.New("gRPC stok client belum terinisialisasi")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := config.StokGRPCClient.TransaksiStok(ctx, &stokproto.TransaksiStokRequest{
		GudangId: it.GudangID.String(), ProdukId: it.ProdukID.String(), Tanggal: tanggal,
		Jenis: grpcJenis, Jumlah: int32(it.Jumlah), Keterangan: keterangan,
	})
	if err != nil {
		return err
	}
	if !resp.Success {
		return errors.New(resp.Message)
	}
	return nil
}

func (s *orderService) UpdateStatus(id, status string) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *orderService) UpdateStatusByUser(id, status, userID string) error {
	owned, err := s.repo.IsOwnedByUser(id, userID)
	if err != nil {
		return err
	}
	if !owned {
		return errors.New("order tidak ditemukan atau bukan milik anda")
	}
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
	return s.repo.RecalculateTotalHarga(orderID)
}
