package service

import (
	"errors"
	"fmt"
	"strings"
	"stok-service/internal/dto"
	"stok-service/internal/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type mutasiService struct {
	repo         StokRepository
	db           *gorm.DB
	gudangClient GudangClient
	produkClient ProdukClient
}

func NewMutasiService(
	repo StokRepository,
	db *gorm.DB,
	gudangClient GudangClient,
	produkClient ProdukClient,
) MutasiService {
	return &mutasiService{
		repo:         repo,
		db:           db,
		gudangClient: gudangClient,
		produkClient: produkClient,
	}
}

func (u *mutasiService) CreateMutasiStok(input dto.CreateMutasiInput) (*entity.MutasiStok, error) {
	if input.GudangAsalID == input.GudangTujuanID {
		return nil, errors.New("gudang asal dan tujuan tidak boleh sama")
	}

	tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	if err != nil {
		return nil, fmt.Errorf("format tanggal salah: %w", err)
	}

	keterangan := ""
	if input.Keterangan != nil {
		keterangan = *input.Keterangan
	}

	tx := u.db.Begin()
	txRepo := u.repo.WithTx(tx)

	stokMasuk, err := txRepo.FindStokMasukByKey(input.GudangAsalID, input.ProdukID, tanggal)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("data stok tidak ditemukan")
	}

	if stokMasuk.StokAkhirBaik < input.Jumlah {
		tx.Rollback()
		return nil, errors.New("stok gudang asal tidak mencukupi")
	}

	stokMasuk.StokAkhirBaik -= input.Jumlah
	stokMasuk.TotalStokAkhir -= input.Jumlah
	if err := txRepo.SaveStokMasuk(stokMasuk); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update stok masuk: %w", err)
	}

	stokKeluar, err := txRepo.FindStokKeluarByKey(input.GudangAsalID, input.ProdukID, tanggal)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, fmt.Errorf("gagal ambil stok keluar: %w", err)
		}
		stokKeluar = &entity.StokKeluarHarian{
			ID:       uuid.New(),
			GudangID: input.GudangAsalID,
			ProdukID: input.ProdukID,
			Tanggal:  time.Now(),
		}
		if err := txRepo.CreateStokKeluar(stokKeluar); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal membuat stok keluar: %w", err)
		}
	}

	stokKeluar.JmlMutasiKeluar += input.Jumlah
	if err := txRepo.SaveStokKeluar(stokKeluar); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update stok keluar: %w", err)
	}

	userID := uuid.MustParse(input.UserID)
	mutasi := entity.MutasiStok{
		ID:                     uuid.New(),
		ProdukID:               input.ProdukID,
		GudangAsalID:           input.GudangAsalID,
		StokAsalMasukHarianID:  stokMasuk.ID,
		StokAsalKeluarHarianID: stokKeluar.ID,
		UserID:                 userID,
		GudangTujuanID:         input.GudangTujuanID,
		Jumlah:                 input.Jumlah,
		Tanggal:                time.Now(),
		Status:                 entity.StatusPending,
		Keterangan:             keterangan,
	}
	if err := txRepo.CreateMutasi(&mutasi); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal membuat mutasi stok: %w", err)
	}

	gudangTujuan, err := u.gudangClient.GetGudangByID(input.GudangTujuanID.String())
	if err != nil {
		tx.Rollback()
		return nil, errors.New("gudang tujuan tidak ditemukan")
	}

	logKeluar := entity.LogStokKeluar{
		ID:                 uuid.New(),
		StokKeluarHarianID: stokKeluar.ID,
		Jam:                time.Now(),
		Jumlah:             input.Jumlah,
		TipeKeluar:         entity.TipeMutasiKeluar,
		UserID:             &userID,
		Keterangan:         fmt.Sprintf("%s Gudang : %s (%s)", keterangan, gudangTujuan.Nama, entity.StatusPending),
		MutasiStokID:       &mutasi.ID,
	}
	if err := txRepo.CreateLogKeluar(&logKeluar); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal membuat log keluar: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal commit: %w", err)
	}
	return &mutasi, nil
}

func (u *mutasiService) TerimaMutasiStok(mutasiID, verifikatorID string) (*entity.MutasiStok, error) {
	uid := uuid.MustParse(verifikatorID)
	tx := u.db.Begin()
	txRepo := u.repo.WithTx(tx)

	mutasi, err := txRepo.FindMutasiByID(mutasiID)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("mutasi tidak ditemukan")
	}

	stokMasuk, err := txRepo.FindStokMasukByKey(mutasi.GudangTujuanID, mutasi.ProdukID, time.Now())
	if err != nil {
		tx.Rollback()
		return nil, errors.New("stok awal untuk produk ini di gudang tujuan tidak ada, buat stok awal terlebih dahulu")
	}

	mutasi.Status = entity.StatusDiterima
	mutasi.UserVerifikatorID = &uid
	mutasi.StokTujuanMasukHarianID = &stokMasuk.ID
	mutasi.UpdatedAt = time.Now()

	stokMasuk.JmlDariMutasi += mutasi.Jumlah
	stokMasuk.TotalStokAkhir += mutasi.Jumlah
	stokMasuk.StokAkhirBaik += mutasi.Jumlah
	stokMasuk.UpdatedAt = time.Now()

	gudangAsal, err := u.gudangClient.GetGudangByID(mutasi.GudangAsalID.String())
	if err != nil {
		tx.Rollback()
		return nil, errors.New("gudang asal tidak ditemukan")
	}

	logMasuk := entity.LogStokMasuk{
		ID:                uuid.New(),
		StokMasukHarianID: stokMasuk.ID,
		Jam:               time.Now(),
		Jumlah:            mutasi.Jumlah,
		TipeMasuk:         entity.TipeMutasiMasuk,
		UserID:            mutasi.UserVerifikatorID,
		MutasiStokID:      &mutasi.ID,
		Keterangan:        fmt.Sprintf("Mutasi Masuk dari Gudang : %s", gudangAsal.Nama),
	}

	logKeluar, err := txRepo.FindLogKeluarByStokAndMutasi(mutasi.StokAsalKeluarHarianID, mutasi.ID)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("log keluar tidak ditemukan")
	}
	logKeluar.Keterangan = strings.ReplaceAll(logKeluar.Keterangan, entity.StatusPending, entity.StatusDiterima)

	if err := txRepo.SaveMutasi(mutasi); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update mutasi: %w", err)
	}
	if err := txRepo.SaveStokMasuk(stokMasuk); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update stok masuk: %w", err)
	}
	if err := txRepo.SaveLogKeluar(logKeluar); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update log keluar: %w", err)
	}
	if err := txRepo.CreateLogMasuk(&logMasuk); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal buat log masuk: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal commit: %w", err)
	}
	return mutasi, nil
}

func (u *mutasiService) TolakMutasiStok(mutasiID, verifikatorID string) (*entity.MutasiStok, error) {
	uid := uuid.MustParse(verifikatorID)
	tx := u.db.Begin()
	txRepo := u.repo.WithTx(tx)

	mutasi, err := txRepo.FindMutasiByID(mutasiID)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("mutasi tidak ditemukan")
	}

	stokMasuk, err := txRepo.FindStokMasukByKey(mutasi.GudangAsalID, mutasi.ProdukID, time.Now())
	if err != nil {
		tx.Rollback()
		return nil, errors.New("stok awal untuk produk ini di gudang asal tidak ada")
	}

	stokKeluar, err := txRepo.FindStokKeluarByKey(mutasi.GudangAsalID, mutasi.ProdukID, time.Now())
	if err != nil {
		tx.Rollback()
		return nil, errors.New("stok keluar harian tidak ditemukan")
	}

	stokMasuk.JmlDariMutasi += mutasi.Jumlah
	stokMasuk.TotalStokAkhir += mutasi.Jumlah
	stokMasuk.StokAkhirBaik += mutasi.Jumlah
	stokMasuk.UpdatedAt = time.Now()

	mutasi.Status = entity.StatusDitolak
	mutasi.UserVerifikatorID = &uid
	mutasi.StokTujuanMasukHarianID = &stokMasuk.ID
	mutasi.UpdatedAt = time.Now()

	stokKeluar.JmlMutasiKeluar -= mutasi.Jumlah
	stokKeluar.UpdatedAt = time.Now()

	gudangTujuan, err := u.gudangClient.GetGudangByID(mutasi.GudangTujuanID.String())
	if err != nil {
		tx.Rollback()
		return nil, errors.New("gudang tujuan tidak ditemukan")
	}

	logMasuk := entity.LogStokMasuk{
		ID:                uuid.New(),
		StokMasukHarianID: stokMasuk.ID,
		Jam:               time.Now(),
		Jumlah:            mutasi.Jumlah,
		TipeMasuk:         entity.TipeMutasiMasuk,
		MutasiStokID:      &mutasi.ID,
		Keterangan:        fmt.Sprintf("Pengembalian Mutasi Tolak dari Gudang : %s", gudangTujuan.Nama),
	}

	logKeluar, err := txRepo.FindLogKeluarByStokAndMutasi(mutasi.StokAsalKeluarHarianID, mutasi.ID)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("log keluar tidak ditemukan")
	}
	logKeluar.Keterangan = strings.ReplaceAll(logKeluar.Keterangan, entity.StatusPending, entity.StatusDitolak)

	if err := txRepo.SaveStokMasuk(stokMasuk); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update stok masuk: %w", err)
	}
	if err := txRepo.SaveStokKeluar(stokKeluar); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update stok keluar: %w", err)
	}
	if err := txRepo.SaveMutasi(mutasi); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update mutasi: %w", err)
	}
	if err := txRepo.SaveLogKeluar(logKeluar); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update log keluar: %w", err)
	}
	if err := txRepo.CreateLogMasuk(&logMasuk); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal buat log masuk: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal commit: %w", err)
	}
	return mutasi, nil
}

func (u *mutasiService) GetMutasiGudangMasuk(userID string, tanggal time.Time) ([]dto.MutasiListResult, error) {
	gudang, err := u.gudangClient.GetGudangByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil gudang: %w", err)
	}

	mutasiList, err := u.repo.FindMutasiByGudangTujuan(uuid.MustParse(gudang.ID), tanggal)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil mutasi: %w", err)
	}

	var results []dto.MutasiListResult
	for _, m := range mutasiList {
		gudangAsal, err := u.gudangClient.GetGudangByID(m.GudangAsalID.String())
		if err != nil {
			continue
		}
		produk, err := u.produkClient.GetProdukByID(m.ProdukID.String())
		if err != nil {
			continue
		}
		results = append(results, dto.MutasiListResult{
			Produk:      produk,
			Mutasi:      dto.FromMutasiStok(&m),
			GudangLawan: gudangAsal,
		})
	}
	return results, nil
}

func (u *mutasiService) ProsesMutasiStok(mutasiID, userID string) (*entity.MutasiStok, error) {
	tx := u.db.Begin()
	txRepo := u.repo.WithTx(tx)

	mutasi, err := txRepo.FindMutasiByID(mutasiID)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("mutasi tidak ditemukan")
	}
	if mutasi.Status != entity.StatusPending {
		tx.Rollback()
		return nil, fmt.Errorf("mutasi tidak dapat diproses, status saat ini: %s", mutasi.Status)
	}

	stokMasuk, err := txRepo.FindStokMasukByKey(mutasi.GudangAsalID, mutasi.ProdukID, time.Now())
	if err != nil {
		tx.Rollback()
		return nil, errors.New("stok gudang asal tidak ditemukan")
	}
	if stokMasuk.StokAkhirBaik < mutasi.Jumlah {
		tx.Rollback()
		return nil, errors.New("stok gudang asal tidak mencukupi untuk diproses")
	}

	uid := uuid.MustParse(userID)
	mutasi.Status = entity.StatusDiproses
	mutasi.UserVerifikatorID = &uid
	mutasi.UpdatedAt = time.Now()

	if err := txRepo.SaveMutasi(mutasi); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update status mutasi: %w", err)
	}

	logKeluar, err := txRepo.FindLogKeluarByStokAndMutasi(mutasi.StokAsalKeluarHarianID, mutasi.ID)
	if err == nil {
		logKeluar.Keterangan = strings.ReplaceAll(logKeluar.Keterangan, entity.StatusPending, entity.StatusDiproses)
		_ = txRepo.SaveLogKeluar(logKeluar)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal commit: %w", err)
	}
	return mutasi, nil
}

func (u *mutasiService) KirimMutasiStok(mutasiID, userID string) (*entity.MutasiStok, error) {
	tx := u.db.Begin()
	txRepo := u.repo.WithTx(tx)

	mutasi, err := txRepo.FindMutasiByID(mutasiID)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("mutasi tidak ditemukan")
	}
	if mutasi.Status != entity.StatusDiproses {
		tx.Rollback()
		return nil, fmt.Errorf("mutasi tidak dapat dikirim, status saat ini: %s", mutasi.Status)
	}

	mutasi.Status = entity.StatusDikirim
	mutasi.UpdatedAt = time.Now()

	if err := txRepo.SaveMutasi(mutasi); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal update status mutasi: %w", err)
	}

	logKeluar, err := txRepo.FindLogKeluarByStokAndMutasi(mutasi.StokAsalKeluarHarianID, mutasi.ID)
	if err == nil {
		logKeluar.Keterangan = strings.ReplaceAll(logKeluar.Keterangan, entity.StatusDiproses, entity.StatusDikirim)
		_ = txRepo.SaveLogKeluar(logKeluar)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal commit: %w", err)
	}
	return mutasi, nil
}

func (u *mutasiService) GetMutasiGudangKeluar(userID string, tanggal time.Time) ([]dto.MutasiListResult, error) {
	gudang, err := u.gudangClient.GetGudangByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil gudang: %w", err)
	}

	mutasiList, err := u.repo.FindMutasiByGudangAsal(uuid.MustParse(gudang.ID), tanggal)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil mutasi: %w", err)
	}

	var results []dto.MutasiListResult
	for _, m := range mutasiList {
		gudangTujuan, err := u.gudangClient.GetGudangByID(m.GudangTujuanID.String())
		if err != nil {
			continue
		}
		produk, err := u.produkClient.GetProdukByID(m.ProdukID.String())
		if err != nil {
			continue
		}
		results = append(results, dto.MutasiListResult{
			Produk:      produk,
			Mutasi:      dto.FromMutasiStok(&m),
			GudangLawan: gudangTujuan,
		})
	}
	return results, nil
}
