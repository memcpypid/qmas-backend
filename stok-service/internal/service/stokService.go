package service

import (
	"errors"
	"fmt"
	"log"
	"stok-service/internal/dto"
	"stok-service/internal/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type stokService struct {
	repo         StokRepository
	db           *gorm.DB
	produkClient ProdukClient
	gudangClient GudangClient
}

func (u *stokService) TransferMutasi(operationKey, gudangAsalID, gudangTujuanID string, items []TransferItem) error {
	if operationKey == "" {
		return errors.New("operation_key wajib diisi")
	}
	asal, err := uuid.Parse(gudangAsalID)
	if err != nil {
		return errors.New("gudang asal tidak valid")
	}
	tujuan, err := uuid.Parse(gudangTujuanID)
	if err != nil {
		return errors.New("gudang tujuan tidak valid")
	}
	today := time.Now()
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	todayEnd := todayStart.Add(24 * time.Hour)
	return u.db.Transaction(func(tx *gorm.DB) error {
		var op entity.StokOperation
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&op, "operation_key = ?", operationKey).Error
		if err == nil {
			if op.Status == "COMPLETED" {
				return nil
			}
			return errors.New("operasi stok sedang diproses")
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		op = entity.StokOperation{OperationKey: operationKey, Status: "PROCESSING"}
		if err = tx.Create(&op).Error; err != nil {
			return err
		}
		for _, item := range items {
			if item.Jumlah <= 0 {
				return errors.New("jumlah harus lebih dari 0")
			}
			produk, e := uuid.Parse(item.ProdukID)
			if e != nil {
				return errors.New("produk tidak valid")
			}
			var stokAsal entity.StokMasukHarian
			if e = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", asal, produk, todayStart, todayEnd).First(&stokAsal).Error; e != nil {
				return errors.New("stok gudang pemasok hari ini tidak ditemukan")
			}
			if stokAsal.StokAkhirBaik < item.Jumlah {
				return fmt.Errorf("stok produk %s tidak mencukupi", item.ProdukID)
			}
			stokAsal.StokAkhirBaik -= item.Jumlah
			stokAsal.TotalStokAkhir -= item.Jumlah
			if e = tx.Save(&stokAsal).Error; e != nil {
				return e
			}
			var keluar entity.StokKeluarHarian
			e = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", asal, produk, todayStart, todayEnd).First(&keluar).Error
			if errors.Is(e, gorm.ErrRecordNotFound) {
				keluar = entity.StokKeluarHarian{ID: uuid.New(), GudangID: asal, ProdukID: produk, Tanggal: today}
				if e = tx.Create(&keluar).Error; e != nil {
					return e
				}
			} else if e != nil {
				return e
			}
			keluar.JmlMutasiKeluar += item.Jumlah
			if e = tx.Save(&keluar).Error; e != nil {
				return e
			}
			if e = tx.Create(&entity.LogStokKeluar{ID: uuid.New(), StokKeluarHarianID: keluar.ID, Jam: today, TipeKeluar: entity.TipeMutasiKeluar, Jumlah: item.Jumlah, Keterangan: "Purchase Order " + operationKey}).Error; e != nil {
				return e
			}
			var stokTujuan entity.StokMasukHarian
			e = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", tujuan, produk, todayStart, todayEnd).First(&stokTujuan).Error
			if errors.Is(e, gorm.ErrRecordNotFound) {
				stokTujuan = entity.StokMasukHarian{ID: uuid.New(), GudangID: tujuan, ProdukID: produk, Tanggal: today}
				if e = tx.Create(&stokTujuan).Error; e != nil {
					return e
				}
			} else if e != nil {
				return e
			}
			stokTujuan.JmlDariMutasi += item.Jumlah
			stokTujuan.StokAkhirBaik += item.Jumlah
			stokTujuan.TotalStokAkhir += item.Jumlah
			if e = tx.Save(&stokTujuan).Error; e != nil {
				return e
			}
			if e = tx.Create(&entity.LogStokMasuk{ID: uuid.New(), StokMasukHarianID: stokTujuan.ID, Jam: today, TipeMasuk: entity.TipeMutasiMasuk, Jumlah: item.Jumlah, Keterangan: "Purchase Order " + operationKey}).Error; e != nil {
				return e
			}
		}
		return tx.Model(&op).Update("status", "COMPLETED").Error
	})
}

func (u *stokService) BatalkanMutasi(gudangID, produkID string, jumlah int, keterangan string) error {
	gudang, err := uuid.Parse(gudangID)
	if err != nil {
		return errors.New("gudang tidak valid")
	}
	produk, err := uuid.Parse(produkID)
	if err != nil {
		return errors.New("produk tidak valid")
	}
	if jumlah <= 0 {
		return errors.New("jumlah harus lebih dari 0")
	}
	today := time.Now()
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	todayEnd := todayStart.Add(24 * time.Hour)
	return u.db.Transaction(func(tx *gorm.DB) error {
		var masuk entity.StokMasukHarian
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", gudang, produk, todayStart, todayEnd).First(&masuk).Error; err != nil {
			return errors.New("stok masuk harian tidak ditemukan")
		}
		var keluar entity.StokKeluarHarian
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", gudang, produk, todayStart, todayEnd).First(&keluar).Error; err != nil {
			return errors.New("stok keluar harian tidak ditemukan")
		}
		if keluar.JmlMutasiKeluar < jumlah {
			return errors.New("jumlah mutasi keluar tidak mencukupi untuk dibatalkan")
		}
		keluar.JmlMutasiKeluar -= jumlah
		masuk.JmlDariMutasi += jumlah
		masuk.StokAkhirBaik += jumlah
		masuk.TotalStokAkhir += jumlah
		if err := tx.Save(&keluar).Error; err != nil {
			return err
		}
		if err := tx.Save(&masuk).Error; err != nil {
			return err
		}
		return tx.Create(&entity.LogStokMasuk{ID: uuid.New(), StokMasukHarianID: masuk.ID, Jam: today, TipeMasuk: entity.TipeMutasiMasuk, Jumlah: jumlah, Keterangan: keterangan}).Error
	})
}

func NewStokService(
	repo StokRepository,
	db *gorm.DB,
	produkClient ProdukClient,
	gudangClient GudangClient,
) StokService {
	return &stokService{
		repo:         repo,
		db:           db,
		produkClient: produkClient,
		gudangClient: gudangClient,
	}
}

func (u *stokService) ClaimOperation(operationKey string) (bool, error) {
	if operationKey == "" {
		return false, nil
	}
	var existing entity.StokOperation
	err := u.db.First(&existing, "operation_key = ?", operationKey).Error
	if err == nil {
		if existing.Status == "COMPLETED" {
			return true, nil
		}
		return false, errors.New("operasi stok sedang diproses")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	op := entity.StokOperation{OperationKey: operationKey, Status: "PROCESSING"}
	if err := u.db.Create(&op).Error; err != nil {
		// A concurrent request may have won the unique-key race.
		if findErr := u.db.First(&existing, "operation_key = ?", operationKey).Error; findErr == nil {
			return existing.Status == "COMPLETED", errors.New("operasi stok sedang diproses")
		}
		return false, err
	}
	return false, nil
}

func (u *stokService) CompleteOperation(operationKey string) error {
	if operationKey == "" {
		return nil
	}
	return u.db.Model(&entity.StokOperation{}).Where("operation_key = ?", operationKey).Update("status", "COMPLETED").Error
}

func (u *stokService) ReleaseOperation(operationKey string) error {
	if operationKey == "" {
		return nil
	}
	return u.db.Delete(&entity.StokOperation{}, "operation_key = ? AND status = ?", operationKey, "PROCESSING").Error
}

func (u *stokService) CreateStokMasuk(input dto.CreateStokMasukInput) (*entity.StokMasukHarian, error) {
	tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	if err != nil {
		return nil, fmt.Errorf("format tanggal salah: %w", err)
	}
	now := time.Now()
	if tanggal.Year() != now.Year() || tanggal.Month() != now.Month() || tanggal.Day() != now.Day() {
		return nil, errors.New("tanggal harus sama dengan hari ini")
	}

	userID := uuid.MustParse(input.UserID)
	gudangID := uuid.MustParse(input.GudangID)
	produkID := uuid.MustParse(input.ProdukID)

	tx := u.db.Begin()
	txRepo := u.repo.WithTx(tx)

	stok, err := txRepo.FindStokMasukByKey(gudangID, produkID, tanggal)

	if err == nil && input.Tipe == entity.StokAwal {
		tx.Rollback()
		return nil, errors.New("stok awal produk ini hari ini sudah ada")
	}

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, fmt.Errorf("gagal ambil stok masuk: %w", err)
		}
		if input.Tipe != entity.StokAwal {
			tx.Rollback()
			return nil, errors.New("stok awal produk ini hari ini belum ada, silahkan tambahkan stok awal terlebih dahulu")
		}
		rusak := 0
		if input.StokAkhirRusak != nil {
			rusak = *input.StokAkhirRusak
		}
		stok = &entity.StokMasukHarian{
			ID:             uuid.New(),
			GudangID:       gudangID,
			ProdukID:       produkID,
			Tanggal:        time.Now(),
			StokAkhirBaik:  input.Jumlah,
			StokAkhirRusak: rusak,
			TotalStokAkhir: input.Jumlah + rusak,
		}
		if err := txRepo.CreateStokMasuk(stok); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal membuat stok masuk: %w", err)
		}
	} else {
		switch input.Tipe {
		case entity.TipeMasukPabrik:
			stok.JmlDariPabrik += input.Jumlah
			stok.StokAkhirBaik += input.Jumlah
		case entity.TipeMutasiMasuk:
			stok.JmlDariMutasi += input.Jumlah
			stok.StokAkhirBaik += input.Jumlah
		case entity.TipeReturKonsumen:
			stok.ReturKonsumen += input.Jumlah
			stok.StokAkhirBaik += input.Jumlah
		default:
			tx.Rollback()
			return nil, errors.New("tipe stok masuk tidak valid")
		}
		stok.TotalStokAkhir += input.Jumlah
		if err := txRepo.SaveStokMasuk(stok); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal menyimpan stok masuk: %w", err)
		}
	}

	keterangan := ""
	if input.Keterangan != nil {
		keterangan = *input.Keterangan
	}
	rusak := 0
	if input.StokAkhirRusak != nil {
		rusak = *input.StokAkhirRusak
	}

	if input.Tipe == entity.StokAwal {
		logBaik := entity.LogStokMasuk{
			ID:                uuid.New(),
			StokMasukHarianID: stok.ID,
			Jam:               time.Now(),
			Jumlah:            input.Jumlah,
			TipeMasuk:         input.Tipe,
			UserID:            &userID,
			Keterangan:        fmt.Sprintf("Stok Baik %d (%s)", input.Jumlah, keterangan),
		}
		if err := txRepo.CreateLogMasuk(&logBaik); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal membuat log stok masuk: %w", err)
		}
		logRusak := entity.LogStokMasuk{
			ID:                uuid.New(),
			StokMasukHarianID: stok.ID,
			Jam:               time.Now(),
			Jumlah:            rusak,
			TipeMasuk:         input.Tipe,
			UserID:            &userID,
			Keterangan:        fmt.Sprintf("Stok Rusak %d (%s)", rusak, keterangan),
		}
		if err := txRepo.CreateLogMasuk(&logRusak); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal membuat log stok rusak: %w", err)
		}
	} else {
		logEntry := entity.LogStokMasuk{
			ID:                uuid.New(),
			StokMasukHarianID: stok.ID,
			Jam:               time.Now(),
			Jumlah:            input.Jumlah,
			TipeMasuk:         input.Tipe,
			UserID:            &userID,
			Keterangan:        keterangan,
		}
		if err := txRepo.CreateLogMasuk(&logEntry); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal membuat log stok masuk: %w", err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal commit transaksi: %w", err)
	}
	return stok, nil
}

func (u *stokService) CreateStokKeluar(input dto.CreateStokKeluarInput) (*entity.StokKeluarHarian, error) {
	tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	if err != nil {
		return nil, fmt.Errorf("format tanggal salah: %w", err)
	}
	now := time.Now()
	if tanggal.Year() != now.Year() || tanggal.Month() != now.Month() || tanggal.Day() != now.Day() {
		return nil, errors.New("tanggal harus sama dengan hari ini")
	}

	userID := uuid.MustParse(input.UserID)
	keterangan := ""
	if input.Keterangan != nil {
		keterangan = *input.Keterangan
	}

	tx := u.db.Begin()
	txRepo := u.repo.WithTx(tx)

	stok, err := txRepo.FindStokKeluarByKey(input.GudangID, input.ProdukID, tanggal)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, fmt.Errorf("gagal ambil stok keluar: %w", err)
		}
		stok = &entity.StokKeluarHarian{
			ID:       uuid.New(),
			GudangID: input.GudangID,
			ProdukID: input.ProdukID,
			Tanggal:  time.Now(),
		}
		if err := txRepo.CreateStokKeluar(stok); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal membuat stok keluar: %w", err)
		}
	}

	switch input.Tipe {
	case entity.TipePenjualan:
		stok.JmlPenjualan += input.Jumlah
	case entity.TipeMutasiKeluar:
		stok.JmlMutasiKeluar += input.Jumlah
	case entity.TipeCSR:
		stok.CSR += input.Jumlah
	case entity.TipePromo:
		stok.Promo += input.Jumlah
	case entity.TipeRusak:
		stok.Rusak += input.Jumlah
	case entity.TipeReturRusakPabrik:
		stok.ReturKePabrik += input.Jumlah
	default:
		tx.Rollback()
		return nil, errors.New("tipe stok keluar tidak valid")
	}

	if err := txRepo.SaveStokKeluar(stok); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal menyimpan stok keluar: %w", err)
	}

	stokMasuk, err := txRepo.FindStokMasukByKey(input.GudangID, input.ProdukID, tanggal)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("stok masuk untuk tanggal ini belum ada")
	}

	switch input.Tipe {
	case entity.TipePenjualan, entity.TipeMutasiKeluar, entity.TipeCSR, entity.TipePromo, entity.TipeRusak:
		if stokMasuk.StokAkhirBaik < input.Jumlah {
			tx.Rollback()
			return nil, errors.New("stok baik tidak mencukupi")
		}
	case entity.TipeReturRusakPabrik:
		if stokMasuk.StokAkhirRusak < input.Jumlah {
			tx.Rollback()
			return nil, errors.New("stok rusak tidak mencukupi")
		}
	}

	switch input.Tipe {
	case entity.TipePenjualan, entity.TipeMutasiKeluar, entity.TipeCSR, entity.TipePromo:
		stokMasuk.StokAkhirBaik -= input.Jumlah
		stokMasuk.TotalStokAkhir -= input.Jumlah
	case entity.TipeRusak:
		stokMasuk.StokAkhirRusak += input.Jumlah
		stokMasuk.StokAkhirBaik -= input.Jumlah
	case entity.TipeReturRusakPabrik:
		stokMasuk.StokAkhirRusak -= input.Jumlah
		stokMasuk.TotalStokAkhir -= input.Jumlah
	}

	if err := txRepo.SaveStokMasuk(stokMasuk); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update stok masuk harian: %w", err)
	}

	logEntry := entity.LogStokKeluar{
		ID:                 uuid.New(),
		StokKeluarHarianID: stok.ID,
		Jam:                time.Now(),
		Jumlah:             input.Jumlah,
		TipeKeluar:         input.Tipe,
		UserID:             &userID,
		Keterangan:         keterangan,
	}
	if err := txRepo.CreateLogKeluar(&logEntry); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal membuat log stok keluar: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal commit transaksi: %w", err)
	}
	return stok, nil
}

func (u *stokService) GetStokGudang(input dto.GetStokGudangInput) ([]dto.StokGudangResult, error) {
	gudang, err := u.gudangClient.GetGudangByUserID(input.UserID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil gudang: %w", err)
	}
	gudangID := uuid.MustParse(gudang.ID)

	masukList, err := u.repo.FindStokMasukListByGudangDate(gudangID, input.Tanggal)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil stok masuk: %w", err)
	}
	keluarList, err := u.repo.FindStokKeluarListByGudangDate(gudangID, input.Tanggal)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil stok keluar: %w", err)
	}

	return u.buildStokResult(masukList, keluarList)
}

func (u *stokService) GetAllStokProdukGudang(userID string) ([]dto.StokGudangResult, error) {
	gudang, err := u.gudangClient.GetGudangByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil gudang: %w", err)
	}
	gudangID := uuid.MustParse(gudang.ID)

	masukList, err := u.repo.FindAllStokMasukByGudang(gudangID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil stok masuk: %w", err)
	}
	keluarList, err := u.repo.FindAllStokKeluarByGudang(gudangID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil stok keluar: %w", err)
	}

	return u.buildStokResult(masukList, keluarList)
}

func (u *stokService) GetStokProdukGudangTerbaru(userID string) ([]dto.StokGudangResult, error) {
	gudang, err := u.gudangClient.GetGudangByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil gudang: %w", err)
	}
	gudangID := uuid.MustParse(gudang.ID)

	loc, _ := time.LoadLocation("Asia/Jakarta")
	today := time.Now().In(loc)

	masukIDs, _ := u.repo.GetDistinctProdukIDsMasuk(gudangID, today)
	keluarIDs, _ := u.repo.GetDistinctProdukIDsKeluar(gudangID, today)

	produkIDMap := map[string]bool{}
	for _, id := range masukIDs {
		produkIDMap[id] = true
	}
	for _, id := range keluarIDs {
		produkIDMap[id] = true
	}

	var produkIDList []string
	for id := range produkIDMap {
		produkIDList = append(produkIDList, id)
	}

	produkMap, err := u.produkClient.GetProdukByIDList(produkIDList)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil produk: %w", err)
	}

	var results []dto.StokGudangResult
	todayStr := today.Format("2006-01-02")
	for _, pid := range produkIDList {
		var masuk entity.StokMasukHarian
		var keluar entity.StokKeluarHarian
		u.db.Preload("LogsMasuk").
			Where("gudang_id = ? AND produk_id = ? AND DATE(created_at) = ?", gudang.ID, pid, todayStr).
			Order("created_at DESC").First(&masuk)
		u.db.Preload("LogsKeluar").
			Where("gudang_id = ? AND produk_id = ? AND DATE(created_at) = ?", gudang.ID, pid, todayStr).
			Order("created_at DESC").First(&keluar)

		results = append(results, dto.StokGudangResult{
			Produk:     produkMap[pid],
			StokMasuk:  []dto.StokMasukHarianResponse{dto.FromStokMasukHarian(&masuk)},
			StokKeluar: []dto.StokKeluarHarianResponse{dto.FromStokKeluarHarian(&keluar)},
		})
	}
	return results, nil
}

func (u *stokService) GetStokMasuk(userID string, tanggal time.Time) ([]dto.StokGudangResult, error) {
	gudang, err := u.gudangClient.GetGudangByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil gudang: %w", err)
	}
	gudangID := uuid.MustParse(gudang.ID)

	masukList, err := u.repo.FindStokMasukListByGudangDate(gudangID, tanggal)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil stok masuk: %w", err)
	}

	produkIDMap := map[string]bool{}
	for _, s := range masukList {
		produkIDMap[s.ProdukID.String()] = true
	}
	var produkIDList []string
	for id := range produkIDMap {
		produkIDList = append(produkIDList, id)
	}

	produkMap, err := u.produkClient.GetProdukByIDList(produkIDList)
	if err != nil {
		log.Println("gagal mengambil produk:", err)
	}

	var results []dto.StokGudangResult
	for i := range masukList {
		results = append(results, dto.StokGudangResult{
			Produk:    produkMap[masukList[i].ProdukID.String()],
			StokMasuk: []dto.StokMasukHarianResponse{dto.FromStokMasukHarian(&masukList[i])},
		})
	}
	return results, nil
}

func (u *stokService) GetStokKeluar(userID string, tanggal time.Time) ([]dto.StokGudangResult, error) {
	gudang, err := u.gudangClient.GetGudangByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil gudang: %w", err)
	}
	gudangID := uuid.MustParse(gudang.ID)

	keluarList, err := u.repo.FindStokKeluarListByGudangDate(gudangID, tanggal)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil stok keluar: %w", err)
	}

	produkIDMap := map[string]bool{}
	for _, s := range keluarList {
		produkIDMap[s.ProdukID.String()] = true
	}
	var produkIDList []string
	for id := range produkIDMap {
		produkIDList = append(produkIDList, id)
	}

	produkMap, err := u.produkClient.GetProdukByIDList(produkIDList)
	if err != nil {
		log.Println("gagal mengambil produk:", err)
	}

	var results []dto.StokGudangResult
	for i := range keluarList {
		results = append(results, dto.StokGudangResult{
			Produk:     produkMap[keluarList[i].ProdukID.String()],
			StokKeluar: []dto.StokKeluarHarianResponse{dto.FromStokKeluarHarian(&keluarList[i])},
		})
	}
	return results, nil
}

func (u *stokService) buildStokResult(masukList []entity.StokMasukHarian, keluarList []entity.StokKeluarHarian) ([]dto.StokGudangResult, error) {
	produkIDMap := map[string]bool{}
	for _, s := range masukList {
		produkIDMap[s.ProdukID.String()] = true
	}
	for _, s := range keluarList {
		produkIDMap[s.ProdukID.String()] = true
	}

	var produkIDList []string
	for id := range produkIDMap {
		produkIDList = append(produkIDList, id)
	}

	produkMap, err := u.produkClient.GetProdukByIDList(produkIDList)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil produk: %w", err)
	}

	resultMap := map[string]*dto.StokGudangResult{}
	for i := range masukList {
		pid := masukList[i].ProdukID.String()
		if resultMap[pid] == nil {
			resultMap[pid] = &dto.StokGudangResult{Produk: produkMap[pid]}
		}
		resultMap[pid].StokMasuk = append(resultMap[pid].StokMasuk, dto.FromStokMasukHarian(&masukList[i]))
	}
	for i := range keluarList {
		pid := keluarList[i].ProdukID.String()
		if resultMap[pid] == nil {
			resultMap[pid] = &dto.StokGudangResult{Produk: produkMap[pid]}
		}
		resultMap[pid].StokKeluar = append(resultMap[pid].StokKeluar, dto.FromStokKeluarHarian(&keluarList[i]))
	}

	var results []dto.StokGudangResult
	for _, r := range resultMap {
		results = append(results, *r)
	}
	return results, nil
}
