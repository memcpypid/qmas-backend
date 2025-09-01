package controller

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"stok-service/config"
	"stok-service/grpcclient"
	"stok-service/helper"
	"stok-service/model"
	"stok-service/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MutasiStokInput struct {
	ProdukID          uuid.UUID `json:"produk_id" binding:"required"`
	GudangAsalID      uuid.UUID `json:"gudang_asal_id" binding:"required"`
	GudangTujuanID    uuid.UUID `json:"gudang_tujuan_id" binding:"required"`
	StokMasukHarianID uuid.UUID `json:"stok_harian_masuk_id" binding:"required"`
	Jumlah            int       `json:"jumlah" binding:"required"`
	Tanggal           string    `json:"tanggal" binding:"required"`
	Keterangan        *string   `json:"keterangan" `
}
type ReturnStokInput struct {
	ProdukID          uuid.UUID `json:"produk_id" binding:"required"`
	GudangAsalID      uuid.UUID `json:"gudang_asal_id" binding:"required"`
	GudangTujuanID    uuid.UUID `json:"gudang_tujuan_id" binding:"required"`
	StokMasukHarianID uuid.UUID `json:"stok_harian_masuk_id" binding:"required"`
	Jumlah            int       `json:"jumlah" binding:"required"`
	Tanggal           string    `json:"tanggal" binding:"required"`
	Keterangan        *string   `json:"keterangan" `
}

// CREATE
func CreateMutasiStok(c *gin.Context) {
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

	var input MutasiStokInput
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}
	keterangan := ""
	if input.Keterangan != nil {
		keterangan = *input.Keterangan
	}
	if input.GudangAsalID == input.GudangTujuanID {
		helper.Error(c, http.StatusBadRequest, "Gudang asal dan tujuan tidak boleh sama!", "")
		return
	}
	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	var stokHarianMasuk model.StokMasukHarian
	if err := tx.Where("id=? AND produk_id=? AND gudang_id=?",
		input.StokMasukHarianID, input.ProdukID, input.GudangAsalID).
		First(&stokHarianMasuk).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Data Stok Tidak Ditemukan!", err.Error())
		return
	}

	if stokHarianMasuk.StokAkhirBaik < input.Jumlah {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Stok gudang asal tidak mencukupi!", "")
		return
	}
	stokHarianMasuk.StokAkhirBaik -= input.Jumlah
	stokHarianMasuk.TotalStokAkhir -= input.Jumlah
	if err := tx.Save(&stokHarianMasuk).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal update stok masuk harian!", err.Error())
		return
	}
	layout := "2006-01-02"
	tanggal, err := time.Parse(layout, input.Tanggal)
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
		return
	}
	var stokHarianKeluar model.StokKeluarHarian
	if err := tx.Where("produk_id=? AND gudang_id=? AND DATE(tanggal)=?",
		input.ProdukID, input.GudangAsalID, tanggal).
		First(&stokHarianKeluar).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			stokHarianKeluar = model.StokKeluarHarian{
				ID:       uuid.New(),
				GudangID: input.GudangAsalID,
				ProdukID: input.ProdukID,
				Tanggal:  time.Now(),
			}
			if err := tx.Create(&stokHarianKeluar).Error; err != nil {
				tx.Rollback()
				helper.Error(c, http.StatusInternalServerError, "Gagal membuat stok keluar harian", err.Error())
				return
			}
		} else {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal ambil stok keluar harian", err.Error())
			return
		}
	}
	stokHarianKeluar.JmlMutasiKeluar += input.Jumlah
	if err := tx.Save(&stokHarianKeluar).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal update stok keluar harian!", err.Error())
		return
	}
	mutasi := model.MutasiStok{
		ID:                     uuid.New(),
		ProdukID:               input.ProdukID,
		GudangAsalID:           input.GudangAsalID,
		StokAsalMasukHarianID:  stokHarianMasuk.ID,
		StokAsalKeluarHarianID: stokHarianKeluar.ID,
		UserID:                 uuid.MustParse(userID),
		GudangTujuanID:         input.GudangTujuanID,
		Jumlah:                 input.Jumlah,
		Tanggal:                time.Now(),
		Status:                 model.StatusPending,
		Keterangan:             keterangan,
	}

	if err := tx.Create(&mutasi).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat mutasi stok", err.Error())
		return
	}
	gudang, err := grpcclient.GetGudangByID(input.GudangTujuanID.String())
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Gudang tujuan tidak ditemukan!", err.Error())
		return
	}
	log := model.LogStokKeluar{
		ID:                 uuid.New(),
		StokKeluarHarianID: stokHarianKeluar.ID,
		Jam:                time.Now(),
		Jumlah:             input.Jumlah,
		TipeKeluar:         model.TipeMutasiKeluar,
		UserID:             &mutasi.UserID,
		Keterangan:         fmt.Sprintf("%s Gudang : %s (%s)", keterangan, gudang.Nama, model.StatusPending),
		MutasiStokID:       &mutasi.ID,
	}

	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat log stok keluar", err.Error())
		return
	}
	tx.Commit()
	helper.Success(c, http.StatusCreated, "Mutasi stok berhasil dibuat", mutasi)
}

// UPDATE
func TerimaMutasiStok(c *gin.Context) {
	idMutasi := c.Param("id")
	userIDInterface, exists := c.Get("UserID")
	if !exists {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER tidak valid!")
		return
	}
	userID, ok := userIDInterface.(string)
	uid, _ := uuid.Parse(userID)
	if !ok {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER bukan string!")
		return
	}
	tx := config.DB.Begin()
	var mutasi model.MutasiStok
	if err := tx.First(&mutasi, "id = ?", idMutasi).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Mutasi tidak ditemukan!", err.Error())
		return
	}

	var StokMasukHarian model.StokMasukHarian
	err := tx.Where("gudang_id = ? AND produk_id = ? AND DATE(tanggal) = ?", mutasi.GudangTujuanID, mutasi.ProdukID, time.Now()).First(&StokMasukHarian).Error
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Stok Awal Untuk Produk Ini Tidak Ada, Silahkan Buat Stok Awal Produk Ini terlebih Dahulu!", err.Error())
		return
	}
	//Update Status Mutasi DITERIMA
	mutasi.Status = model.StatusDiterima
	mutasi.UserVerifikatorID = &uid
	mutasi.StokTujuanMasukHarianID = &StokMasukHarian.ID
	mutasi.UpdatedAt = time.Now()
	//Update Stok Harian Masuk Gudang Tujuan
	StokMasukHarian.JmlDariMutasi += mutasi.Jumlah
	StokMasukHarian.TotalStokAkhir += mutasi.Jumlah
	StokMasukHarian.StokAkhirBaik += mutasi.Jumlah
	StokMasukHarian.UpdatedAt = time.Now()

	gudang, err := grpcclient.GetGudangByID(mutasi.GudangAsalID.String())
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Gudang Asal tidak ditemukan!", err.Error())
		return
	}
	log := model.LogStokMasuk{
		ID:                uuid.New(),
		StokMasukHarianID: StokMasukHarian.ID,
		Jam:               time.Now(),
		Jumlah:            mutasi.Jumlah,
		TipeMasuk:         model.TipeMutasiMasuk,
		UserID:            mutasi.UserVerifikatorID,
		MutasiStokID:      &(mutasi.ID),
		Keterangan:        fmt.Sprintf("Mutasi Masuk dari Gudang : %s", gudang.Nama),
	}

	var logKeluar model.LogStokKeluar
	err = tx.Where("stok_keluar_harian_id = ? AND mutasi_stok_id = ?", mutasi.StokAsalKeluarHarianID, mutasi.ID).First(&logKeluar).Error
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Stok Awal Anda Tidak Ada, Silahkan Buat Stok Awal terlebih Dahulu!", err.Error())
		return
	}
	logKeluar.Keterangan = strings.ReplaceAll(logKeluar.Keterangan, model.StatusPending, model.StatusDiterima)
	if err := tx.Save(&mutasi).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal memverifikasi mutasi!", err.Error())
		return
	}
	if err := tx.Save(&StokMasukHarian).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal memverifikasi mutasi!", err.Error())
		return
	}
	if err := tx.Save(&logKeluar).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat stok masuk", err.Error())
		return
	}
	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok masuk", err.Error())
		return
	}
	tx.Commit()
	encrypted, err := utils.EncryptAESJSON(mutasi)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Mutasi berhasil diverifikasi!", encrypted)
}

// UPDATE
func TolakMutasiStok(c *gin.Context) {
	idMutasi := c.Param("id")
	userIDInterface, exists := c.Get("UserID")
	if !exists {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER tidak valid!")
		return
	}
	userID, ok := userIDInterface.(string)
	uid, _ := uuid.Parse(userID)
	if !ok {
		helper.Error(c, http.StatusBadRequest, "ID USER tidak valid!", "ID USER bukan string!")
		return
	}

	tx := config.DB.Begin()
	var mutasi model.MutasiStok
	if err := tx.First(&mutasi, "id = ?", idMutasi).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Mutasi tidak ditemukan!", err.Error())
		return
	}
	var StokMasukHarian model.StokMasukHarian
	err := tx.Where("gudang_id = ? AND produk_id = ?  AND id = ? AND DATE(tanggal) = ?", mutasi.GudangAsalID, mutasi.ProdukID, mutasi.StokAsalMasukHarianID, time.Now()).First(&StokMasukHarian).Error
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Stok Awal Untuk Produk Ini Tidak Ada, Silahkan Buat Stok Awal Produk Ini terlebih Dahulu!", err.Error())
		return
	}
	var StokKeluarHarian model.StokKeluarHarian
	err = tx.Where("gudang_id = ? AND produk_id = ?  AND id = ? AND DATE(tanggal) = ?", mutasi.GudangAsalID, mutasi.ProdukID, mutasi.StokAsalKeluarHarianID, time.Now()).First(&StokKeluarHarian).Error
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Stok Awal Untuk Produk Ini Tidak Ada, Silahkan Buat Stok Awal Produk Ini terlebih Dahulu!", err.Error())
		return
	}
	//Kembalikan Stok Harian Gudang Asal
	StokMasukHarian.JmlDariMutasi += mutasi.Jumlah
	StokMasukHarian.TotalStokAkhir += mutasi.Jumlah
	StokMasukHarian.StokAkhirBaik += mutasi.Jumlah
	StokMasukHarian.UpdatedAt = time.Now()
	//Update Status Mutasi, Dan Kembalikan Ke Gudang Asal
	mutasi.Status = model.StatusDitolak
	mutasi.UserVerifikatorID = &uid
	mutasi.StokTujuanMasukHarianID = &StokMasukHarian.ID
	mutasi.UpdatedAt = time.Now()
	//Kembalikan Stok Keluar Harian Gudang Asal
	StokKeluarHarian.JmlMutasiKeluar -= mutasi.Jumlah
	StokKeluarHarian.UpdatedAt = time.Now()

	gudang, err := grpcclient.GetGudangByID(mutasi.GudangTujuanID.String())
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Gudang Asal tidak ditemukan!", err.Error())
		return
	}
	log := model.LogStokMasuk{
		ID:                uuid.New(),
		StokMasukHarianID: StokMasukHarian.ID,
		Jam:               time.Now(),
		Jumlah:            mutasi.Jumlah,
		TipeMasuk:         model.TipeMutasiMasuk,
		MutasiStokID:      &(mutasi.ID),
		Keterangan:        fmt.Sprintf("Pengembalian Mutasi Tolak dari Gudang : %s", gudang.Nama),
	}

	var logKeluar model.LogStokKeluar
	err = tx.Where("stok_keluar_harian_id = ? AND mutasi_stok_id = ?", mutasi.StokAsalKeluarHarianID, mutasi.ID).First(&logKeluar).Error
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Gagal memverifikasi mutasi!", err.Error())
		return
	}
	logKeluar.Keterangan = strings.ReplaceAll(logKeluar.Keterangan, model.StatusPending, model.StatusDitolak)

	if err := tx.Save(&StokMasukHarian).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal memverifikasi mutasi!", err.Error())
		return
	}
	if err := tx.Save(&StokKeluarHarian).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal memverifikasi mutasi!", err.Error())
		return
	}
	if err := tx.Save(&mutasi).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal memverifikasi mutasi!", err.Error())
		return
	}
	if err := tx.Save(&logKeluar).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat stok masuk", err.Error())
		return
	}
	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Log Stok masuk", err.Error())
		return
	}
	tx.Commit()
	encrypted, err := utils.EncryptAESJSON(mutasi)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Mutasi berhasil diverifikasi!", encrypted)
}

// GET
func GetMutasiStokGudangMasuk(c *gin.Context) {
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
	dateParam := c.Query("tanggal")
	var tanggal time.Time
	var err error
	if dateParam != "" {
		tanggal, err = time.Parse("2006-01-02", dateParam)
		if err != nil {
			helper.Error(c, http.StatusBadRequest, "Format tanggal salah! Gunakan YYYY-MM-DD", err.Error())
			return
		}
	} else {
		tanggal = time.Now()
	}
	// Ambil gudang tujuan (penerima) berdasarkan UserID
	gudangTujuanResp, err := grpcclient.GetGudangByUserID(userID)
	if err != nil {
		log.Println("Gagal mengambil data gudang tujuan:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang tujuan!", err.Error())
		return
	}

	// Ambil mutasi stok yang masuk ke gudang tujuan
	var mutasiList []model.MutasiStok
	if err := config.DB.Where("gudang_tujuan_id = ? AND DATE(tanggal) =?", gudangTujuanResp.Id, tanggal).Find(&mutasiList).Error; err != nil {
		log.Println("Gagal mengambil data mutasi stok:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data mutasi stok!", err.Error())
		return
	}

	// Buat slice untuk response lengkap
	var response []gin.H

	for _, m := range mutasiList {
		// Ambil informasi gudang asal (pengirim)
		gudangAsalResp, err := grpcclient.GetGudangByID(m.GudangAsalID.String())
		if err != nil {
			log.Println("Gagal mengambil data gudang asal:", err)
			continue // skip mutasi ini kalau error
		}
		produk, err := grpcclient.GetProdukByID(m.ProdukID.String())
		if err != nil {
			log.Println("Gagal mengambil data produk :", err)
			continue // skip mutasi ini kalau error
		}
		response = append(response, map[string]interface{}{
			"produk":      produk,
			"mutasi":      m,
			"gudang_asal": gudangAsalResp,
		})
	}
	if len(response) == 0 {
		response = []gin.H{}
	}
	encrypted, err := utils.EncryptAESJSON(response)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Mutasi Gudang Tujuan!", encrypted)
}

// GET
func GetMutasiStokGudangKeluar(c *gin.Context) {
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
	dateParam := c.Query("tanggal")
	var tanggal time.Time
	var err error
	if dateParam != "" {
		tanggal, err = time.Parse("2006-01-02", dateParam)
		if err != nil {
			helper.Error(c, http.StatusBadRequest, "Format tanggal salah! Gunakan YYYY-MM-DD", err.Error())
			return
		}
	} else {
		tanggal = time.Now()
	}
	// Ambil gudang asal berdasarkan UserID
	gudangAsalResp, err := grpcclient.GetGudangByUserID(userID)
	if err != nil {
		log.Println("Gagal mengambil data gudang asal:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang asal!", err.Error())
		return
	}

	// Ambil data mutasi stok
	var mutasiList []model.MutasiStok
	if err := config.DB.Where("gudang_asal_id = ? AND DATE(tanggal) = ?", gudangAsalResp.Id, tanggal).Find(&mutasiList).Error; err != nil {
		log.Println("Gagal mengambil data Mutasi Stok:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data mutasi stok!", err.Error())
		return
	}

	// Buat slice untuk response lengkap
	var response []gin.H

	for _, m := range mutasiList {
		// Ambil informasi gudang tujuan
		gudangTujuanResp, err := grpcclient.GetGudangByID(m.GudangTujuanID.String())
		if err != nil {
			log.Println("Gagal mengambil data gudang tujuan:", err)
			continue // skip mutasi ini kalau error
		}
		produk, err := grpcclient.GetProdukByID(m.ProdukID.String())
		if err != nil {
			log.Println("Gagal mengambil data produk :", err)
			continue // skip mutasi ini kalau error
		}

		response = append(response, map[string]interface{}{
			"mutasi":        m,
			"produk":        produk,
			"gudang_tujuan": gudangTujuanResp,
		})
	}
	if len(response) == 0 {
		response = []gin.H{}
	}
	encrypted, err := utils.EncryptAESJSON(response)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Mutasi Gudang Tujuan!", encrypted)
}

// Create
func CreateReturnPabrikStok(c *gin.Context) {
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

	var input MutasiStokInput
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}
	keterangan := ""
	if input.Keterangan != nil {
		keterangan = *input.Keterangan
	}
	if input.GudangAsalID == input.GudangTujuanID {
		helper.Error(c, http.StatusBadRequest, "Gudang asal dan tujuan tidak boleh sama!", "")
		return
	}
	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	var stokHarianMasuk model.StokMasukHarian
	if err := tx.Where("id=? AND produk_id=? AND gudang_id=?",
		input.StokMasukHarianID, input.ProdukID, input.GudangAsalID).
		First(&stokHarianMasuk).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Data Stok Tidak Ditemukan!", err.Error())
		return
	}

	if stokHarianMasuk.StokAkhirRusak < input.Jumlah {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Stok gudang asal tidak mencukupi!", "")
		return
	}
	stokHarianMasuk.StokAkhirRusak -= input.Jumlah
	stokHarianMasuk.TotalStokAkhir -= input.Jumlah
	if err := tx.Save(&stokHarianMasuk).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal update stok masuk harian!", err.Error())
		return
	}
	layout := "2006-01-02"
	tanggal, err := time.Parse(layout, input.Tanggal)
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
		return
	}
	var stokHarianKeluar model.StokKeluarHarian
	if err := tx.Where("produk_id=? AND gudang_id=? AND DATE(tanggal)=?",
		input.ProdukID, input.GudangAsalID, tanggal).
		First(&stokHarianKeluar).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			stokHarianKeluar = model.StokKeluarHarian{
				ID:       uuid.New(),
				GudangID: input.GudangAsalID,
				ProdukID: input.ProdukID,
				Tanggal:  time.Now(),
			}
			if err := tx.Create(&stokHarianKeluar).Error; err != nil {
				tx.Rollback()
				helper.Error(c, http.StatusInternalServerError, "Gagal membuat stok keluar harian", err.Error())
				return
			}
		} else {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal ambil stok keluar harian", err.Error())
			return
		}
	}
	stokHarianKeluar.ReturKePabrik += input.Jumlah
	if err := tx.Save(&stokHarianKeluar).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal update stok keluar harian!", err.Error())
		return
	}
	mutasi := model.MutasiStok{
		ID:                     uuid.New(),
		ProdukID:               input.ProdukID,
		GudangAsalID:           input.GudangAsalID,
		StokAsalMasukHarianID:  stokHarianMasuk.ID,
		StokAsalKeluarHarianID: stokHarianKeluar.ID,
		UserID:                 uuid.MustParse(userID),
		GudangTujuanID:         input.GudangTujuanID,
		Jumlah:                 input.Jumlah,
		Tanggal:                time.Now(),
		Status:                 model.StatusPending,
		Keterangan:             keterangan,
	}

	if err := tx.Create(&mutasi).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat mutasi stok", err.Error())
		return
	}
	gudang, err := grpcclient.GetGudangByID(input.GudangTujuanID.String())
	if err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Gudang tujuan tidak ditemukan!", err.Error())
		return
	}
	log := model.LogStokKeluar{
		ID:                 uuid.New(),
		StokKeluarHarianID: stokHarianKeluar.ID,
		Jam:                time.Now(),
		Jumlah:             input.Jumlah,
		TipeKeluar:         model.TipeReturRusakPabrik,
		UserID:             &mutasi.UserID,
		Keterangan:         fmt.Sprintf("%s Gudang : %s (%s)", keterangan, gudang.Nama, model.StatusPending),
		MutasiStokID:       &mutasi.ID,
	}

	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat log stok keluar", err.Error())
		return
	}
	tx.Commit()
	helper.Success(c, http.StatusCreated, "Mutasi stok berhasil dibuat", mutasi)
}
