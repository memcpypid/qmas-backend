package controller

import (
	"net/http"
	"time"

	"stok-service/config"
	"stok-service/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreateLogStokInput struct {
	GudangID   uuid.UUID `json:"gudang_id" binding:"required"`
	ProdukID   uuid.UUID `json:"produk_id" binding:"required"`
	Jumlah     int       `json:"jumlah" binding:"required"`
	Tipe       string    `json:"tipe" binding:"required"`// MASUK | KELUAR
	Keterangan string    `json:"keterangan"`
	CreatedBy  uuid.UUID `json:"created_by" binding:"required"`
}

func CreateLogStok(c *gin.Context) {
	var input CreateLogStokInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log := model.LogStok{
		ID:         uuid.New(),
		GudangID:   input.GudangID,
		ProdukID:   input.ProdukID,
		Jumlah:     input.Jumlah,
		Tipe:       input.Tipe,
		Keterangan: input.Keterangan,
		Tanggal:    time.Now(),
		CreatedBy:  input.CreatedBy,
		IsApproved: true,
	}

	if err := config.DB.Create(&log).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat log stok"})
		return
	}

	c.JSON(http.StatusCreated, log)
}

func GetAllLogStok(c *gin.Context) {
	var logs []model.LogStok
	if err := config.DB.Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data log stok"})
		return
	}
	c.JSON(http.StatusOK, logs)
}
