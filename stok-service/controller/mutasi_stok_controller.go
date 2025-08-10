package controller

import (
	"log"
	"net/http"
	"time"

	"stok-service/config"
	"stok-service/grpcclient"
	"stok-service/helper"
	"stok-service/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MutasiStokInput struct {
	ProdukID       uuid.UUID `json:"produk_id" binding:"required"`
	GudangAsalID   uuid.UUID `json:"gudang_asal_id" binding:"required"`
	GudangTujuanID uuid.UUID `json:"gudang_tujuan_id" binding:"required"`
	Jumlah         int       `json:"jumlah" binding:"required"`
	Tanggal        string    `json:"tanggal" binding:"required"`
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
	tx := config.DB.Begin()
	// tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	// if err != nil {
	// 	helper.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
	// 	return
	// }
	mutasi := model.MutasiStok{
		ID:             uuid.New(),
		ProdukID:       input.ProdukID,
		GudangAsalID:   input.GudangAsalID,
		UserID:         uuid.MustParse(userID),
		GudangTujuanID: input.GudangTujuanID,
		Jumlah:         input.Jumlah,
		Tanggal:        time.Now(),
		Status:         model.StatusPending,
	}
	if err := tx.Create(&mutasi).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Mutasi Baru!", err.Error())
		return
	}
	tx.Commit()
	helper.Success(c, http.StatusCreated, "Mutasi stok dibuat", mutasi)
}
func GetMutasiStokGudangTujuan(c *gin.Context) {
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
	var Mutasi []model.MutasiStok
	if err := config.DB.Find(&Mutasi, "gudang_tujuan_id =?", gudangRespon.Id).Error; err != nil {
		log.Println("Gagal mengambil data Mutasi Stok:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Mutasi Gudang Tujuan!", Mutasi)
}
func GetMutasiStokGudang(c *gin.Context) {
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
	var Mutasi []model.MutasiStok
	if err := config.DB.Find(&Mutasi, "gudang_asal_id =?", gudangRespon.Id).Error; err != nil {
		log.Println("Gagal mengambil data Mutasi Stok:", err)
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Mutasi Gudang Tujuan!", Mutasi)
}
