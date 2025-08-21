package controller

import (
	"fmt"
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
	Keterangan     *string `json:"keterangan" `
}

type StokKeluarInput struct {
	GudangID   uuid.UUID `json:"gudang_id" binding:"required"`
	ProdukID   uuid.UUID `json:"produk_id" binding:"required"`
	Tanggal    string    `json:"tanggal" binding:"required"`
	Tipe       string    `json:"tipe" binding:"required"`
	Jumlah     int       `json:"jumlah" binding:"required"`
	Keterangan *string   `json:"keterangan" `
}

// Create
func CreateStokMasuk(c *gin.Context) {
	userIDInterface, exists := c.Get("UserID")
	if !exists {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER tidak valid!")
		return
	}
	userIDs, ok := userIDInterface.(string)
	if !ok {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER bukan string!")
		return
	}
	userID := uuid.MustParse(userIDs)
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
	now := time.Now()
	log.Println("Tanggal valid:", tanggal)
	log.Println("Tanggal hari Ini:", now)
	if tanggal.Year() != now.Year() || tanggal.Month() != now.Month() || tanggal.Day() != now.Day() {
		helper.Error(c, http.StatusBadRequest, "Tanggal harus sama dengan hari ini", "Tanggal harus sama dengan hari ini")
		return
	}
	log.Println("Tanggal valid:", tanggal)
	tx := config.DB.Begin()
	var stok model.StokMasukHarian
	err = tx.Where("gudang_id = ? AND produk_id = ? AND DATE(tanggal) = ?", input.GudangID, input.ProdukID, tanggal).
		First(&stok).Error
	if err == nil && input.Tipe == model.StokAwal {
		helper.Error(c, http.StatusFound, "Stok Awal Produk Ini, Hari Ini Sudah Ada!", "Stok Awal Produk Ini, Hari Ini Sudah Ada!")
		return
	}
	if err != nil {
		if err == gorm.ErrRecordNotFound && input.Tipe == model.StokAwal {
			stok = model.StokMasukHarian{
				ID:             uuid.New(),
				GudangID:       uuid.MustParse(input.GudangID),
				ProdukID:       uuid.MustParse(input.ProdukID),
				Tanggal:        time.Now(),
				StokAkhirBaik:  input.Jumlah,
				StokAkhirRusak: *input.StokAkhirRusak,
				TotalStokAkhir: input.Jumlah + *input.StokAkhirRusak,
			}
			tx.Create(&stok)
		} else if err == gorm.ErrRecordNotFound && input.Tipe != model.StokAwal {
			helper.Error(c, http.StatusNotFound, "Stok Awal Produk Ini, Hari Ini Belum Ada!. Silahkan Tambahkan Stok Awal Terlebih Dahulu!", "Stok Awal Produk Ini, Hari Ini Sudah Ada!. Silahkan Tambahkan Stok Awal Terlebih Dahulu!")
			return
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
			helper.Error(c, http.StatusBadRequest, "Tipe Stok Masuk Tidak Valid!", "Tipe Stok Masuk Tidak Valid!")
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
			UserID:            &userID,
			Keterangan:        fmt.Sprintf("Stok Baik %d (%s)", input.Jumlah, *input.Keterangan),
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
			UserID:            &userID,
			Keterangan:        fmt.Sprintf("Stok Rusak %d (%s)", rusak, *input.Keterangan),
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
			UserID:            &userID,
			Keterangan:        *input.Keterangan,
		}
		if err := tx.Create(&log).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok masuk", err.Error())
		}
	}

	tx.Commit()
	encrypted, err := utils.EncryptAESJSON(stok)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, "Stok masuk dicatat", encrypted)
}
func CreateStokKeluar(c *gin.Context) {
	userIDInterface, exists := c.Get("UserID")
	if !exists {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER tidak valid!")
		return
	}
	userIDs, ok := userIDInterface.(string)
	if !ok {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER bukan string!")
		return
	}
	userID := uuid.MustParse(userIDs)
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
	err = tx.Where("gudang_id = ? AND produk_id = ? AND DATE(tanggal) = ?", input.GudangID, input.ProdukID, tanggal).
		First(&stok).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			stok = model.StokKeluarHarian{
				ID:       uuid.New(),
				GudangID: input.GudangID,
				ProdukID: input.ProdukID,
				Tanggal:  time.Now(),
			}
			tx.Create(&stok)
		} else {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal ambil stok keluar", err.Error())
			return
		}
	}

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
	if err := tx.Save(&stok).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan stok keluar", err.Error())
		return
	}
	var stokMasuk model.StokMasukHarian
	err = tx.Where("gudang_id = ? AND produk_id = ? AND DATE(tanggal) = ?", input.GudangID, input.ProdukID, tanggal).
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
	log := model.LogStokKeluar{
		ID:                 uuid.New(),
		StokKeluarHarianID: stok.ID,
		Jam:                time.Now(),
		Jumlah:             input.Jumlah,
		TipeKeluar:         input.Tipe,
		UserID:             &userID,
		Keterangan:         *input.Keterangan,
	}

	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok Keluar", err.Error())
		return
	}

	tx.Commit()
	encrypted, err := utils.EncryptAESJSON(stok)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, "Stok Keluar dicatat", encrypted)
}

// Get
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
	gudangRespon, err := grpcclient.GetGudangByUserID(userID)
	if err != nil {
		log.Println("Gagal mengambil data gudang:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
		return
	}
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
func GetStokProdukGudangTerbaru(c *gin.Context) {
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
	gudangRespon, err := grpcclient.GetGudangByUserID(userID)
	if err != nil {
		log.Println("Gagal mengambil data gudang:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
		return
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	today := time.Now().In(loc).Format("2006-01-02")

	var produkIDs []string
	config.DB.Model(&model.StokMasukHarian{}).
		Where("gudang_id = ? AND DATE(tanggal) = ?", gudangRespon.Id, today).
		Pluck("DISTINCT produk_id", &produkIDs)

	var produkKeluarIDs []string
	config.DB.Model(&model.StokKeluarHarian{}).
		Where("gudang_id = ? AND DATE(tanggal) = ?", gudangRespon.Id, today).
		Pluck("DISTINCT produk_id", &produkKeluarIDs)

	produkIDMap := map[string]bool{}
	for _, pid := range produkIDs {
		produkIDMap[pid] = true
	}
	for _, pid := range produkKeluarIDs {
		produkIDMap[pid] = true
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
	result := []gin.H{}
	for _, pid := range produkIDList {
		var stokMasuk model.StokMasukHarian
		var stokKeluar model.StokKeluarHarian

		config.DB.Preload("LogsMasuk").
			Where("gudang_id = ? AND produk_id = ? AND DATE(created_at) = ?", gudangRespon.Id, pid, today).
			Order("created_at DESC").
			First(&stokMasuk)

		config.DB.Preload("LogsKeluar").
			Where("gudang_id = ? AND produk_id = ? AND DATE(created_at) = ?", gudangRespon.Id, pid, today).
			Order("created_at DESC").
			First(&stokKeluar)

		result = append(result, gin.H{
			"produk":      produkMap[pid],
			"stok_masuk":  stokMasuk,
			"stok_keluar": stokKeluar,
		})
	}
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil mengambil data stok terakhir hari ini!", encrypted)
}
func GetStokMasuk(c *gin.Context) {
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
	var stokMasuk []model.StokMasukHarian
	if err := config.DB.Preload("LogsMasuk").
		Where("gudang_id = ? AND DATE(tanggal) =?", gudangRespon.Id, tanggal).
		Find(&stokMasuk).Error; err != nil {
		log.Println("Gagal mengambil data stok masuk:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok masuk!", err.Error())
		return
	}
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
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil mengambil stok masuk!", encrypted)
}
func GetStokKeluar(c *gin.Context) {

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
	var stokKeluar []model.StokKeluarHarian
	if err := config.DB.Preload("LogsKeluar").
		Where("gudang_id = ? AND DATE(tanggal) =?", gudangRespon.Id, tanggal).
		Find(&stokKeluar).Error; err != nil {
		log.Println("Gagal mengambil data stok keluar:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok keluar!", err.Error())
		return
	}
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
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil mengambil stok keluar!", encrypted)
}
