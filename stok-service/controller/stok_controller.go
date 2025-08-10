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
	GudangID       string  `json:"gudang_id" binding:"required"`
	ProdukID       string  `json:"produk_id" binding:"required"`
	Tanggal        string  `json:"tanggal" binding:"required"`
	Tipe           string  `json:"tipe" binding:"required"`
	Jumlah         int     `json:"jumlah" binding:"required"`
	StokAkhirRusak *int    `json:"stok_akhir_rusak"`
	UserID         string  `json:"user_id" binding:"required"`
	Keterangan     *string `json:"keterangan" `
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
		if input.StokAkhirRusak != nil && *input.StokAkhirRusak != 0 && input.Tipe == model.StokAwal {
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
	if input.StokAkhirRusak != nil && *input.StokAkhirRusak != 0 {
		rusak = *input.StokAkhirRusak
	} else {
		rusak = 0
	}
	if input.Tipe == model.StokAwal {
		log := model.LogStokMasuk{
			ID:                uuid.New(),
			StokMasukHarianID: stok.ID,
			Jam:               time.Now(),
			Jumlah:            input.Jumlah,
			TipeMasuk:         input.Tipe,
			UserID:            uuid.MustParse(input.UserID),
			Keterangan:        *input.Keterangan,
		}
		if err := tx.Create(&log).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok masuk", err.Error())
		}
		log2 := model.LogStokMasuk{
			ID:                uuid.New(),
			StokMasukHarianID: stok.ID,
			Jam:               time.Now(),
			Jumlah:            rusak,
			TipeMasuk:         input.Tipe,
			UserID:            uuid.MustParse(input.UserID),
			Keterangan:        *input.Keterangan,
		}
		if err := tx.Create(&log2).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok masuk", err.Error())
		}

	} else {
		log := model.LogStokMasuk{
			ID:                uuid.New(),
			StokMasukHarianID: stok.ID,
			Jam:               time.Now(),
			Jumlah:            input.Jumlah,
			TipeMasuk:         input.Tipe,
			UserID:            uuid.MustParse(input.UserID),
			Keterangan:        *input.Keterangan,
		}
		if err := tx.Create(&log).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok masuk", err.Error())
		}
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
	GudangID   uuid.UUID `json:"gudang_id" binding:"required"`
	ProdukID   uuid.UUID `json:"produk_id" binding:"required"`
	Tanggal    string    `json:"tanggal" binding:"required"`
	Tipe       string    `json:"tipe" binding:"required"`
	Jumlah     int       `json:"jumlah" binding:"required"`
	UserID     uuid.UUID `json:"user_id" binding:"required"`
	Keterangan *string   `json:"keterangan" `
}

func CreateStokKeluar(c *gin.Context) {
	var input StokKeluarInput
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}
	layout := "2006-01-02"
	tanggal, err := time.Parse(layout, input.Tanggal)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
		return
	}
	now := time.Now()
	log.Println("Tanggal valid:", tanggal)
	log.Println("Tanggal hari Ini:", now)
	if tanggal.Year() != now.Year() || tanggal.Month() != now.Month() || tanggal.Day() != now.Day() {
		helper.Error(c, http.StatusBadRequest, "Tanggal harus sama dengan hari ini", "Tanggal harus sama dengan hari ini")
		return
	}
	log.Println("Tanggal valid:", tanggal)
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
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			tx.Rollback()
			helper.Error(c, http.StatusNotFound, "Stok Masuk Untuk Tanggal Ini Belum ada!", err.Error())
			return
		}

	}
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
		Keterangan:         *input.Keterangan,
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

	// Jika tidak ada di cache, ambil data stok dari DB
	var stokMasuk []model.StokMasukHarian
	var stokKeluar []model.StokKeluarHarian

	if err := config.DB.Preload("LogsMasuk").
		Where("gudang_id = ?", gudangRespon.Id).
		Find(&stokMasuk).Error; err != nil {
		log.Println("Gagal mengambil data stok masuk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok masuk!", err.Error())
		return
	}
	if err := config.DB.Preload("LogsKeluar").
		Where("gudang_id = ?", gudangRespon.Id).
		Find(&stokKeluar).Error; err != nil {
		log.Println("Gagal mengambil data stok keluar:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok keluar!", err.Error())
		return
	}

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

	produkList, err := grpcclient.GetProdukByIDList(produkIDList)
	if err != nil {
		log.Println("Gagal mengambil data produk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk!", err.Error())
		return
	}

	produkMap := make(map[string]*proto.ProdukResponse)
	for _, p := range produkList.Produk {
		produkMap[p.Id] = p
	}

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

	var finalResult []gin.H
	for _, data := range resultMap {
		finalResult = append(finalResult, data)
	}
	if len(finalResult) == 0 {
		finalResult = []gin.H{}
	}

	encrypted, err := utils.EncryptAESJSON(finalResult)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil mengambil data produk dan stok!", encrypted)
}

func GetStokMasuk(c *gin.Context) {
	// Ambil UserID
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

	// Ambil data gudang
	gudangRespon, err := grpcclient.GetGudangByUserID(userID)
	if err != nil {
		log.Println("Gagal mengambil data gudang:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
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
	// Ambil stok masuk
	var stokMasuk []model.StokMasukHarian
	if err := config.DB.Preload("LogsMasuk").
		Where("gudang_id = ? AND tanggal =?", gudangRespon.Id, tanggal).
		Find(&stokMasuk).Error; err != nil {
		log.Println("Gagal mengambil data stok masuk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok masuk!", err.Error())
		return
	}

	// Ambil produk terkait
	produkIDMap := map[string]bool{}
	for _, s := range stokMasuk {
		produkIDMap[s.ProdukID.String()] = true
	}
	var produkIDList []string
	for pid := range produkIDMap {
		produkIDList = append(produkIDList, pid)
	}
	produkList, err := grpcclient.GetProdukByIDList(produkIDList)
	if err != nil {
		log.Println("Gagal mengambil data produk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk!", err.Error())
		return
	}
	produkMap := make(map[string]*proto.ProdukResponse)
	for _, p := range produkList.Produk {
		produkMap[p.Id] = p
	}

	// Gabungkan
	var result []gin.H
	for _, s := range stokMasuk {
		result = append(result, gin.H{
			"produk":     produkMap[s.ProdukID.String()],
			"stok_masuk": s,
		})
	}
	if len(result) == 0 {
		result = []gin.H{}
	}
	// Enkripsi & kirim
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil mengambil stok masuk!", encrypted)
}

func GetStokKeluar(c *gin.Context) {
	// Ambil UserID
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

	// Ambil data gudang
	gudangRespon, err := grpcclient.GetGudangByUserID(userID)
	if err != nil {
		log.Println("Gagal mengambil data gudang:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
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
	// Ambil stok keluar
	var stokKeluar []model.StokKeluarHarian
	if err := config.DB.Preload("LogsKeluar").
		Where("gudang_id = ? AND tanggal =?", gudangRespon.Id, tanggal).
		Find(&stokKeluar).Error; err != nil {
		log.Println("Gagal mengambil data stok keluar:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok keluar!", err.Error())
		return
	}

	// Ambil produk terkait
	produkIDMap := map[string]bool{}
	for _, s := range stokKeluar {
		produkIDMap[s.ProdukID.String()] = true
	}
	var produkIDList []string
	for pid := range produkIDMap {
		produkIDList = append(produkIDList, pid)
	}
	produkList, err := grpcclient.GetProdukByIDList(produkIDList)
	if err != nil {
		log.Println("Gagal mengambil data produk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk!", err.Error())
		return
	}
	produkMap := make(map[string]*proto.ProdukResponse)
	for _, p := range produkList.Produk {
		produkMap[p.Id] = p
	}

	// Gabungkan
	var result []gin.H
	for _, s := range stokKeluar {
		result = append(result, gin.H{
			"produk":      produkMap[s.ProdukID.String()],
			"stok_keluar": s,
		})
	}
	if len(result) == 0 {
		result = []gin.H{}
	}
	// Enkripsi & kirim
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil mengambil stok keluar!", encrypted)
}
