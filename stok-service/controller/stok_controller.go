package controller

import (
	"log"
	"net/http"
	"stok-service/config"
	"stok-service/grpcclient"
	"stok-service/helper"
	"stok-service/model"
	"stok-service/produk-service/proto"
	"stok-service/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StokMasukInput struct {
	GudangID       string     `json:"gudang_id" binding:"required"`
	ProdukID       string     `json:"produk_id" binding:"required"`
	Tanggal        string     `json:"tanggal" binding:"required"`
	Tipe           string     `json:"tipe" binding:"required"`
	Jumlah         int        `json:"jumlah" binding:"required"`
	StokAkhirRusak *int       `json:"stok_akhir_rusak"`
	MutasiStokID   *uuid.UUID `json:"mutasi_stok_id"`
	UserID         string     `json:"user_id" binding:"required"`
}

func CreateStokMasuk(c *gin.Context) {
	var input StokMasukInput
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}

	tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
		return
	}
	tx := config.DB.Begin()
	var stok model.StokMasukHarian
	err = tx.Where("gudang_id = ? AND produk_id = ? AND tanggal = ?", input.GudangID, input.ProdukID, tanggal).
		First(&stok).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			stok = model.StokMasukHarian{
				ID:             uuid.New(),
				GudangID:       uuid.MustParse(input.GudangID),
				ProdukID:       uuid.MustParse(input.ProdukID),
				Tanggal:        tanggal,
				StokAkhirBaik:  input.Jumlah,
				StokAkhirRusak: *input.StokAkhirRusak,
				TotalStokAkhir: input.Jumlah + *input.StokAkhirRusak,
			}
			tx.Create(&stok)
		} else {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal ambil stok masuk", err.Error())
			return
		}
	} else {
		switch input.Tipe {
		case model.TipeMasukPabrik:
			stok.JmlDariPabrik += input.Jumlah
			stok.StokAkhirBaik += input.Jumlah
		case model.TipeMutasiMasuk:
			stok.JmlDariMutasi += input.Jumlah
			stok.StokAkhirBaik += input.Jumlah
		case model.TipeReturKonsumen:
			stok.ReturKonsumen += input.Jumlah
			stok.StokAkhirBaik += input.Jumlah
		default:
			tx.Rollback()
			helper.Error(c, http.StatusBadRequest, "Tipe Stok Masuk Tidak Valid Atau Stok Awal Bulan Ini Sudah Ada!", "Tipe Stok Masuk Tidak Valid Atau Stok Awal Bulan Ini Sudah Ada!")
			return
		}
		if input.StokAkhirRusak != nil {
			stok.StokAkhirRusak += *input.StokAkhirRusak
			stok.TotalStokAkhir += stok.JmlDariPabrik + stok.JmlDariMutasi + stok.ReturKonsumen + stok.StokAkhirRusak
		} else {
			stok.TotalStokAkhir += input.Jumlah
		}
		if err := tx.Save(&stok).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal Membuat stok masuk", err.Error())
			return
		}
	}
	var rusak = 0
	if input.StokAkhirRusak != nil {
		rusak = *input.StokAkhirRusak
	} else {
		rusak = 0
	}
	log := model.LogStokMasuk{
		ID:                uuid.New(),
		StokMasukHarianID: stok.ID,
		Jam:               time.Now(),
		Jumlah:            input.Jumlah + rusak,
		TipeMasuk:         input.Tipe,
		UserID:            uuid.MustParse(input.UserID),
	}
	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok masuk", err.Error())
	}
	tx.Commit()
	// encrypted, err := utils.EncryptAESJSON(stok)
	// if err != nil {
	// 	helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
	// 	return
	// }
	helper.Success(c, http.StatusCreated, "Stok masuk dicatat", stok)
}

// ===============================

type StokKeluarInput struct {
	GudangID     uuid.UUID  `json:"gudang_id" binding:"required"`
	ProdukID     uuid.UUID  `json:"produk_id" binding:"required"`
	Tanggal      string     `json:"tanggal" binding:"required"`
	Tipe         string     `json:"tipe" binding:"required"`
	Jumlah       int        `json:"jumlah" binding:"required"`
	MutasiStokID *uuid.UUID `json:"mutasi_stok_id"` // optional
	UserID       uuid.UUID  `json:"user_id" binding:"required"`
}

func CreateStokKeluar(c *gin.Context) {
	var input StokKeluarInput
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}

	tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
		return
	}

	tx := config.DB.Begin()

	var stok model.StokKeluarHarian
	err = tx.Where("gudang_id = ? AND produk_id = ? AND tanggal = ?", input.GudangID, input.ProdukID, tanggal).
		First(&stok).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			stok = model.StokKeluarHarian{
				ID:       uuid.New(),
				GudangID: input.GudangID,
				ProdukID: input.ProdukID,
				Tanggal:  tanggal,
			}
			tx.Create(&stok)
		} else {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal ambil stok keluar", err.Error())
			return
		}
	}

	// Update jumlah sesuai tipe
	switch input.Tipe {
	case model.TipePenjualan:
		stok.JmlPenjualan += input.Jumlah
	case model.TipeMutasiKeluar:
		stok.JmlMutasiKeluar += input.Jumlah
	case model.TipeCSR:
		stok.CSR += input.Jumlah
	case model.TipePromo:
		stok.Promo += input.Jumlah
	case model.TipeRusak:
		stok.Rusak += input.Jumlah
	case model.TipeReturRusakPabrik:
		stok.ReturKePabrik += input.Jumlah

	default:
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Tipe Stok Keluar Tidak Valid!", "Tipe tidak dikenali")
		return
	}

	// Simpan data stok keluar
	if err := tx.Save(&stok).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan stok keluar", err.Error())
		return
	}

	// Update stok masuk harian (stok akhir)
	var stokMasuk model.StokMasukHarian
	err = tx.Where("gudang_id = ? AND produk_id = ? AND tanggal = ?", input.GudangID, input.ProdukID, tanggal).
		First(&stokMasuk).Error

	if err == nil {
		switch input.Tipe {
		case model.TipePenjualan:
			stokMasuk.StokAkhirBaik -= input.Jumlah
			stokMasuk.TotalStokAkhir -= input.Jumlah
		case model.TipeMutasiKeluar:
			stokMasuk.StokAkhirBaik -= input.Jumlah
			stokMasuk.TotalStokAkhir -= input.Jumlah
		case model.TipeCSR:
			stokMasuk.StokAkhirBaik -= input.Jumlah
			stokMasuk.TotalStokAkhir -= input.Jumlah
		case model.TipePromo:
			stokMasuk.StokAkhirBaik -= input.Jumlah
			stokMasuk.TotalStokAkhir -= input.Jumlah
		case model.TipeRusak:
			stokMasuk.StokAkhirRusak += input.Jumlah
			stokMasuk.StokAkhirBaik -= input.Jumlah
		case model.TipeReturRusakPabrik:
			stokMasuk.StokAkhirRusak -= input.Jumlah
			stokMasuk.TotalStokAkhir -= input.Jumlah
		}

		if stokMasuk.TotalStokAkhir < 0 {
			stokMasuk.TotalStokAkhir = 0
		}
		if err := tx.Save(&stokMasuk).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal update stok masuk harian", err.Error())
			return
		}
	}

	// Simpan log stok keluar
	log := model.LogStokKeluar{
		ID:                 uuid.New(),
		StokKeluarHarianID: stok.ID,
		Jam:                time.Now(),
		Jumlah:             input.Jumlah,
		TipeKeluar:         input.Tipe,
		UserID:             input.UserID,
		MutasiStokID:       input.MutasiStokID,
	}

	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok Keluar", err.Error())
		return
	}

	tx.Commit()
	helper.Success(c, http.StatusCreated, "Stok Keluar dicatat", stok)
}
func GetStokGudang(c *gin.Context) {
	userIDInterface, exists := c.Get("UserID")
	if !exists {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER tidak valid!")
		return
	}
	userID, ok := userIDInterface.(string)
	if !ok {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER bukan string!")
		return
	}
	GudangRespon, err := grpcclient.GetGudangByUserID(string(userID))
	if err != nil {
		log.Println("Gagal mengambil data produk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk!", err.Error())
		return
	}
	dateParam := c.Query("tanggal")
	var tanggal time.Time
	if dateParam != "" {
		tanggal, err = time.Parse("2006-01-02", dateParam)
		if err != nil {
			helper.Error(c, http.StatusBadRequest, "Format tanggal salah! Gunakan YYYY-MM-DD", err.Error())
			return
		}
	} else {
		tanggal = time.Now()
	}
	var stokMasuk []model.StokMasukHarian
	var stokKeluar []model.StokKeluarHarian

	if err := config.DB.Preload("LogsMasuk").Where("gudang_id = ? AND tanggal = ?", GudangRespon.Id, tanggal.Format("2006-01-02")).Find(&stokMasuk).Error; err != nil {
		log.Println("Gagal mengambil data produk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk!", err.Error())
		return
	}
	if err := config.DB.Preload("LogsKeluar").Where("gudang_id = ? AND tanggal = ?", GudangRespon.Id, tanggal.Format("2006-01-02")).Find(&stokKeluar).Error; err != nil {
		log.Println("Gagal mengambil data produk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk!", err.Error())
		return
	}
	produkIDMap := make(map[string]bool)
	for _, s := range stokMasuk {
		produkIDMap[s.ProdukID.String()] = true
	}
	for _, s := range stokKeluar {
		produkIDMap[s.ProdukID.String()] = true
	}

	var produkIDList []string
	for pid := range produkIDMap {
		produkIDList = append(produkIDList, pid)
	}

	// Ambil detail produk via gRPC
	produkList, err := grpcclient.GetProdukByIDList(produkIDList)
	if err != nil {
		log.Println("Gagal mengambil data produk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk!", err.Error())
		return
	}

	// Buat map produk
	produkMap := make(map[string]*proto.ProdukResponse)
	for _, p := range produkList.Produk {
		produkMap[p.Id] = p
	}

	// Map akhir {produk_id: {produk, stok_masuk: [], stok_keluar: []}}
	resultMap := make(map[string]gin.H)

	for _, s := range stokMasuk {
		pid := s.ProdukID.String()
		if _, ok := resultMap[pid]; !ok {
			resultMap[pid] = gin.H{
				"produk":      produkMap[pid],
				"stok_masuk":  []model.StokMasukHarian{},
				"stok_keluar": []model.StokKeluarHarian{},
			}
		}
		arr := resultMap[pid]["stok_masuk"].([]model.StokMasukHarian)
		resultMap[pid]["stok_masuk"] = append(arr, s)
	}

	for _, s := range stokKeluar {
		pid := s.ProdukID.String()
		if _, ok := resultMap[pid]; !ok {
			resultMap[pid] = gin.H{
				"produk":      produkMap[pid],
				"stok_masuk":  []model.StokMasukHarian{},
				"stok_keluar": []model.StokKeluarHarian{},
			}
		}
		arr := resultMap[pid]["stok_keluar"].([]model.StokKeluarHarian)
		resultMap[pid]["stok_keluar"] = append(arr, s)
	}

	// Ubah ke array
	var finalResult []gin.H
	for _, data := range resultMap {
		finalResult = append(finalResult, data)
	}
	encrypted, err := utils.EncryptAESJSON(finalResult)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil mengambil data stok!", encrypted)
}
func GetAllStokProdukGudang(c *gin.Context) {
	// Ambil UserID dari context
	userIDInterface, exists := c.Get("UserID")
	if !exists {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER tidak valid!")
		return
	}
	userID, ok := userIDInterface.(string)
	if !ok {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER bukan string!")
		return
	}

	// Ambil data gudang milik user dari gRPC
	gudangRespon, err := grpcclient.GetGudangByUserID(userID)
	if err != nil {
		log.Println("Gagal mengambil data gudang:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
		return
	}

	// Ambil data stok
	var stokMasuk []model.StokMasukHarian
	var stokKeluar []model.StokKeluarHarian

	if err := config.DB.Preload("LogsMasuk").
		Where("gudang_id = ?", gudangRespon.Id).
		Find(&stokMasuk).Error; err != nil {
		log.Println("Gagal mengambil data gudang:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
		return
	}
	if err := config.DB.Preload("LogsKeluar").
		Where("gudang_id = ?", gudangRespon.Id).
		Find(&stokKeluar).Error; err != nil {
		log.Println("Gagal mengambil data gudang:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
		return
	}

	// Ambil semua produk ID yang ada di stok
	produkIDMap := map[string]bool{}
	for _, s := range stokMasuk {
		produkIDMap[s.ProdukID.String()] = true
	}
	for _, s := range stokKeluar {
		produkIDMap[s.ProdukID.String()] = true
	}

	var produkIDList []string
	for pid := range produkIDMap {
		produkIDList = append(produkIDList, pid)
	}

	// Ambil detail produk via gRPC
	produkList, err := grpcclient.GetProdukByIDList(produkIDList)
	if err != nil {
		log.Println("Gagal mengambil data produk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk!", err.Error())
		return
	}

	// Buat map produk berdasarkan ID
	produkMap := make(map[string]*proto.ProdukResponse)
	for _, p := range produkList.Produk {
		produkMap[p.Id] = p
	}

	// Susun hasil akhir: produk -> stok masuk/keluar
	resultMap := make(map[string]gin.H)
	for _, s := range stokMasuk {
		pid := s.ProdukID.String()
		if _, ok := resultMap[pid]; !ok {
			resultMap[pid] = gin.H{
				"produk":      produkMap[pid],
				"stok_masuk":  []model.StokMasukHarian{},
				"stok_keluar": []model.StokKeluarHarian{},
			}
		}
		resultMap[pid]["stok_masuk"] = append(resultMap[pid]["stok_masuk"].([]model.StokMasukHarian), s)
	}
	for _, s := range stokKeluar {
		pid := s.ProdukID.String()
		if _, ok := resultMap[pid]; !ok {
			resultMap[pid] = gin.H{
				"produk":      produkMap[pid],
				"stok_masuk":  []model.StokMasukHarian{},
				"stok_keluar": []model.StokKeluarHarian{},
			}
		}
		resultMap[pid]["stok_keluar"] = append(resultMap[pid]["stok_keluar"].([]model.StokKeluarHarian), s)
	}

	// Ubah ke array untuk response
	var finalResult []gin.H
	for _, data := range resultMap {
		finalResult = append(finalResult, data)
	}
	if len(finalResult) == 0 {
		finalResult = []gin.H{} // atau []interface{}{}
	}
	encrypted, err := utils.EncryptAESJSON(finalResult)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil mengambil data produk dan stok!", encrypted)
}
