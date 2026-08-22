package service

import (
	"errors"
	"fmt"
	"order-service/internal/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type purchaseOrderService struct {
	repo PurchaseOrderRepository
	db   *gorm.DB
}

func NewPurchaseOrderService(repo PurchaseOrderRepository, db *gorm.DB) PurchaseOrderService {
	return &purchaseOrderService{repo: repo, db: db}
}

func (s *purchaseOrderService) GetAll(limit, offset int) ([]entity.PurchaseOrder, int64, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *purchaseOrderService) GetByID(id string) (*entity.PurchaseOrder, error) {
	return s.repo.GetByID(id)
}

func (s *purchaseOrderService) Create(input CreatePOInput) (*entity.PurchaseOrder, error) {
	gudangAsal, _ := uuid.Parse(input.GudangAsalID)
	gudangTujuan, _ := uuid.Parse(input.GudangTujuanID)
	createdBy, _ := uuid.Parse(input.CreatedByID)

	po := &entity.PurchaseOrder{
		ID:             uuid.New(),
		NomorPO:        input.NomorPO,
		NomorFaktur:    input.NomorFaktur,
		GudangAsalID:   gudangAsal,
		GudangTujuanID: gudangTujuan,
		CreatedByID:    createdBy,
		Catatan:        input.Catatan,
		MOU:            input.MOU,
		Keterangan:     input.Keterangan,
		Tanggal:        time.Now(),
		Status:         "PENDING",
	}
	if input.TanggalJatuhTempo != nil {
		t, err := time.Parse("2006-01-02", *input.TanggalJatuhTempo)
		if err == nil {
			po.TanggalJatuhTempo = &t
		}
	}

	for _, item := range input.Items {
		produkID, _ := uuid.Parse(item.ProdukID)
		total := float64(item.Jumlah) * item.HargaSatuan
		if item.Diskon != nil {
			total = total * float64(100-*item.Diskon) / 100
		}
		po.Items = append(po.Items, entity.PurchaseOrderItem{
			ID:              uuid.New(),
			PurchaseOrderID: po.ID,
			ProdukID:        produkID,
			Jumlah:          item.Jumlah,
			HargaSatuan:     item.HargaSatuan,
			TotalHarga:      total,
			Diskon:          item.Diskon,
		})
	}
	return po, s.repo.Create(po)
}

func (s *purchaseOrderService) Update(id string, input CreatePOInput) (*entity.PurchaseOrder, error) {
	po, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	po.NomorPO = input.NomorPO
	po.NomorFaktur = input.NomorFaktur
	po.GudangTujuanID, _ = uuid.Parse(input.GudangTujuanID)
	po.Catatan = input.Catatan
	po.MOU = input.MOU
	po.Keterangan = input.Keterangan

	po.Items = nil
	for _, item := range input.Items {
		produkID, _ := uuid.Parse(item.ProdukID)
		total := float64(item.Jumlah) * item.HargaSatuan
		if item.Diskon != nil {
			total = total * float64(100-*item.Diskon) / 100
		}
		po.Items = append(po.Items, entity.PurchaseOrderItem{
			ID:              uuid.New(),
			PurchaseOrderID: po.ID,
			ProdukID:        produkID,
			Jumlah:          item.Jumlah,
			HargaSatuan:     item.HargaSatuan,
			TotalHarga:      total,
			Diskon:          item.Diskon,
		})
	}
	return po, s.repo.Update(po)
}

func (s *purchaseOrderService) UpdateStatus(id, status string) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *purchaseOrderService) UpdateFaktur(id, nomorFaktur string) error {
	return s.repo.UpdateFaktur(id, nomorFaktur)
}

func (s *purchaseOrderService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *purchaseOrderService) ListByUser(userID string) ([]entity.PurchaseOrder, error) {
	type GudangUserRow struct{ GudangID string }
	var rows []GudangUserRow
	s.db.Raw("SELECT gudang_id::text FROM gudang_users WHERE user_id = ?", userID).Scan(&rows)
	if len(rows) == 0 {
		return []entity.PurchaseOrder{}, nil
	}
	var ids []string
	for _, r := range rows {
		ids = append(ids, r.GudangID)
	}
	return s.repo.GetByGudangIDs(ids)
}

func (s *purchaseOrderService) ProsesPO(id, userID string, input ProsesPOInput) (*entity.PurchaseOrder, error) {
	po, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if po.Status != "PENDING" {
		return nil, errors.New("PO harus berstatus PENDING untuk diproses")
	}

	// Cek stok di gudang tujuan untuk setiap item
	for _, item := range po.Items {
		var stok entity.StokMasukHarian
		err := s.db.
			Where("gudang_id = ? AND produk_id = ?", po.GudangTujuanID, item.ProdukID).
			Order("tanggal DESC").First(&stok).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("stok produk di gudang tujuan belum tersedia (produk_id: %s)", item.ProdukID)
		}
		if err != nil {
			return nil, err
		}
		if stok.StokAkhirBaik < item.Jumlah {
			return nil, fmt.Errorf("stok tidak mencukupi (tersedia: %d, diminta: %d)", stok.StokAkhirBaik, item.Jumlah)
		}
	}

	uid, _ := uuid.Parse(userID)
	po.Status = "DIPROSES"
	po.VerifiedByID = &uid
	po.MOU = input.MOU
	if input.Catatan != "" {
		po.Catatan = input.Catatan
	}
	if input.Keterangan != "" {
		po.Keterangan = input.Keterangan
	}
	if input.TanggalJatuhTempo != "" {
		t, err := time.Parse("2006-01-02", input.TanggalJatuhTempo)
		if err != nil {
			return nil, errors.New("format tanggal jatuh tempo salah, gunakan YYYY-MM-DD")
		}
		po.TanggalJatuhTempo = &t
	}

	// Update diskon per item
	for _, upd := range input.Items {
		for i, item := range po.Items {
			if item.ID.String() == upd.ID {
				po.Items[i].Diskon = upd.Diskon
				total := float64(item.Jumlah) * item.HargaSatuan
				if upd.Diskon != nil && *upd.Diskon > 0 {
					total = total - total*float64(*upd.Diskon)/100.0
				}
				po.Items[i].TotalHarga = total
			}
		}
	}

	if err := s.repo.Update(po); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *purchaseOrderService) TolakPO(id, userID string) (*entity.PurchaseOrder, error) {
	po, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if po.Status != "PENDING" {
		return nil, errors.New("PO hanya bisa ditolak saat berstatus PENDING")
	}
	uid := uuid.MustParse(userID)
	po.Status = "DITOLAK"
	po.VerifiedByID = &uid
	if err := s.repo.Update(po); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *purchaseOrderService) KirimPO(id, userID string) (*entity.PurchaseOrder, error) {
	po, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if po.Status != "DIPROSES" {
		return nil, errors.New("PO harus berstatus DIPROSES sebelum dikirim")
	}
	uid := uuid.MustParse(userID)
	po.Status = "DIKIRIM"
	po.VerifiedByID = &uid
	if err := s.repo.Update(po); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *purchaseOrderService) TerimaPO(id, userID string) (*entity.PurchaseOrder, error) {
	po, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if po.Status != "DIKIRIM" {
		return nil, errors.New("PO belum dikirim, tidak bisa diterima")
	}

	uid, _ := uuid.Parse(userID)
	tx := s.db.Begin()

	for _, item := range po.Items {
		tanggal := time.Now()

		// Cek stok masuk harian di gudang tujuan (hari ini)
		var stokTujuan entity.StokMasukHarian
		err := tx.Where("gudang_id = ? AND produk_id = ? AND DATE(tanggal) = ?",
			po.GudangTujuanID, item.ProdukID, tanggal.Format("2006-01-02")).
			First(&stokTujuan).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, fmt.Errorf("stok produk di gudang tujuan tidak ditemukan hari ini (produk_id: %s)", item.ProdukID)
		}
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		if stokTujuan.StokAkhirBaik < item.Jumlah {
			tx.Rollback()
			return nil, fmt.Errorf("stok gudang tujuan tidak cukup (tersedia: %d, dibutuhkan: %d)", stokTujuan.StokAkhirBaik, item.Jumlah)
		}

		// Potong stok tujuan
		stokTujuan.StokAkhirBaik -= item.Jumlah
		stokTujuan.TotalStokAkhir -= item.Jumlah
		if err := tx.Save(&stokTujuan).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		// Cek/buat stok keluar harian gudang tujuan
		var stokKeluar entity.StokKeluarHarian
		err = tx.Where("gudang_id = ? AND produk_id = ?", po.GudangTujuanID, item.ProdukID).
			Order("tanggal DESC").First(&stokKeluar).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			stokKeluar = entity.StokKeluarHarian{
				ID:           uuid.New(),
				GudangID:     po.GudangTujuanID,
				ProdukID:     item.ProdukID,
				Tanggal:      time.Now(),
				JmlPenjualan: item.Jumlah,
			}
			if err := tx.Create(&stokKeluar).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
		} else if err != nil {
			tx.Rollback()
			return nil, err
		} else {
			stokKeluar.JmlPenjualan += item.Jumlah
			if err := tx.Save(&stokKeluar).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
		}

		// Log keluar gudang tujuan
		logKeluar := entity.LogStokKeluar{
			ID:                 uuid.New(),
			StokKeluarHarianID: stokKeluar.ID,
			Jam:                time.Now(),
			TipeKeluar:         "PENJUALAN",
			Jumlah:             item.Jumlah,
			Keterangan:         fmt.Sprintf("Purchase Order ke Gudang Asal melalui PO %s", po.NomorPO),
			UserID:             &uid,
		}
		if err := tx.Create(&logKeluar).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		// Cek/buat stok masuk harian gudang asal
		var stokAsal entity.StokMasukHarian
		err = tx.Where("gudang_id = ? AND produk_id = ? AND DATE(tanggal) = ?",
			po.GudangAsalID, item.ProdukID, tanggal.Format("2006-01-02")).
			First(&stokAsal).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			stokAsal = entity.StokMasukHarian{
				ID:             uuid.New(),
				GudangID:       po.GudangAsalID,
				ProdukID:       item.ProdukID,
				Tanggal:        time.Now(),
				StokAkhirBaik:  item.Jumlah,
				TotalStokAkhir: item.Jumlah,
			}
			if err := tx.Create(&stokAsal).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
		} else if err != nil {
			tx.Rollback()
			return nil, err
		} else {
			stokAsal.StokAkhirBaik += item.Jumlah
			stokAsal.TotalStokAkhir += item.Jumlah
			if err := tx.Save(&stokAsal).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
		}

		// Log masuk gudang asal
		logMasuk := entity.LogStokMasuk{
			ID:                uuid.New(),
			StokMasukHarianID: stokAsal.ID,
			Jam:               time.Now(),
			TipeMasuk:         "PENJUALAN",
			Jumlah:            item.Jumlah,
			Keterangan:        fmt.Sprintf("Purchase Order dari Gudang Tujuan melalui PO %s", po.NomorPO),
			UserID:            &uid,
		}
		if err := tx.Create(&logMasuk).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	po.Status = "SELESAI"
	po.VerifiedByID = &uid
	if err := tx.Save(po).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	tx.Commit()
	return s.repo.GetByID(id)
}

func (s *purchaseOrderService) UpdateHargaItemPO(items []UpdateHargaItemPOInput) error {
	for _, item := range items {
		total := item.HargaSatuan * float64(item.Jumlah)
		if item.Diskon > 0 {
			total = total - total*float64(item.Diskon)/100.0
		}
		if err := s.repo.UpdateItemHarga(item.ID, item.HargaSatuan, item.Jumlah, item.Diskon, total); err != nil {
			return err
		}
	}
	return nil
}

func (s *purchaseOrderService) UpdateItemsPO(id string, input CreatePOInput) (*entity.PurchaseOrder, error) {
	po, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	po.NomorFaktur = input.NomorFaktur
	po.NomorPO = input.NomorPO
	po.Catatan = input.Catatan

	var newItems []entity.PurchaseOrderItem
	for _, item := range input.Items {
		produkID, _ := uuid.Parse(item.ProdukID)
		total := float64(item.Jumlah) * item.HargaSatuan
		if item.Diskon != nil {
			total = total - total*float64(*item.Diskon)/100.0
		}
		newItems = append(newItems, entity.PurchaseOrderItem{
			ID:              uuid.New(),
			PurchaseOrderID: po.ID,
			ProdukID:        produkID,
			Jumlah:          item.Jumlah,
			HargaSatuan:     item.HargaSatuan,
			TotalHarga:      total,
			Diskon:          item.Diskon,
		})
	}

	tx := s.db.Begin()
	if err := tx.Save(po).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Where("purchase_order_id = ?", po.ID).Delete(&entity.PurchaseOrderItem{}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if len(newItems) > 0 {
		if err := tx.Create(&newItems).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}
	tx.Commit()

	return s.repo.GetByID(id)
}
