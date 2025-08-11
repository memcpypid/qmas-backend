package controller

import (
	"fmt"
	"log"
	"net/http"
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
		Keterangan:         fmt.Sprintf("%s Gudang : %s", keterangan, gudang.Nama),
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

func TerimaMutasiStok(c *gin.Context) {
	id := c.Param("id")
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
	var mutasi model.MutasiStok
	if err := config.DB.First(&mutasi, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Mutasi tidak ditemukan!", err.Error())
		return
	}
	uid, _ := uuid.Parse(userID)
	mutasi.Status = model.StatusDiterima
	mutasi.UserVerifikatorID = &uid
	mutasi.UpdatedAt = time.Now()

	if err := config.DB.Save(&mutasi).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal memverifikasi mutasi!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Mutasi berhasil diverifikasi!", mutasi)
}

func TolakMutasiStok(c *gin.Context) {
	id := c.Param("id")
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
	var mutasi model.MutasiStok
	if err := config.DB.First(&mutasi, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Mutasi tidak ditemukan!", err.Error())
		return
	}
	uid, _ := uuid.Parse(userID)
	mutasi.Status = model.StatusDitolak
	mutasi.UserVerifikatorID = &uid
	mutasi.UpdatedAt = time.Now()
	if err := config.DB.Save(&mutasi).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menolak mutasi!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Mutasi berhasil ditolak!", mutasi)
}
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
