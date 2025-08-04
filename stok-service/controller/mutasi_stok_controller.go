package controller

import (
	"net/http"
	"time"

	"stok-service/config"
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
	UserID := c.GetString("user_id")
	// if !ok {
	// 	helper.Error(c, http.StatusBadRequest, "Input tidak valid", "Input tidak valid")
	// 	return
	// }
	var input MutasiStokInput
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}
	tx := config.DB.Begin()
	tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
		return
	}

	mutasi := model.MutasiStok{
		ID:             uuid.New(),
		ProdukID:       input.ProdukID,
		GudangAsalID:   input.GudangAsalID,
		UserID:         uuid.MustParse(UserID),
		GudangTujuanID: input.GudangTujuanID,
		Jumlah:         input.Jumlah,
		Tanggal:        tanggal,
		Status:         model.StatusPending,
	}
	if err := tx.Create(&mutasi).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Mutasi Baru!", err.Error())
		return
	}

	// Otomatis buat stok keluar dari gudang asal
	c.Set("Content-Type", "application/json")
	CreateStokKeluar(&gin.Context{
		Request: c.Request,
		Writer:  c.Writer,
		Keys: map[string]interface{}{
			"json": StokKeluarInput{
				GudangID:     input.GudangAsalID,
				ProdukID:     input.ProdukID,
				Tanggal:      input.Tanggal,
				Jumlah:       input.Jumlah,
				MutasiStokID: &mutasi.ID,
				UserID:       mutasi.UserID,
			},
		},
	})

	helper.Success(c, http.StatusCreated, "Mutasi stok dibuat", mutasi)
}
