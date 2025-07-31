package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"stok-service/config"
	"stok-service/helper"
	"stok-service/model"
	"stok-service/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CreateMutasiStokInput struct {
	ProdukID       uuid.UUID `json:"produk_id" binding:"required"`
	GudangAsalID   uuid.UUID `json:"gudang_asal_id" binding:"required"`
	GudangTujuanID uuid.UUID `json:"gudang_tujuan_id" binding:"required"`
	Jumlah         int       `json:"jumlah" binding:"required,min=1"`
	Catatan        string    `json:"catatan"`
	CreatedBy      uuid.UUID `json:"created_by" binding:"required"`
}

func CreateMutasiStok(c *gin.Context) {
	var input CreateMutasiStokInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	kode := GenerateKodeMutasi()
	mutasi := model.MutasiStok{
		ID:             uuid.New(),
		KodeMutasi:     kode,
		ProdukID:       input.ProdukID,
		GudangAsalID:   input.GudangAsalID,
		GudangTujuanID: input.GudangTujuanID,
		Jumlah:         input.Jumlah,
		Status:         "PENDING",
		Catatan:        input.Catatan,
		CreatedBy:      input.CreatedBy,
	}
	if err := config.DB.Create(&mutasi).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat mutasi stok"})
		return
	}
	encrypted, err := utils.EncryptAESJSON(mutasi)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Membuat Data Data Mutasi!", encrypted)
}

func GetAllMutasiStok(c *gin.Context) {
	var data []model.MutasiStok
	var total int64

	limitQuery := c.DefaultQuery("limit", "10")
	offsetQuery := c.DefaultQuery("offset", "0")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	limit, err := strconv.Atoi(limitQuery)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 10
	}
	offset, err := strconv.Atoi(offsetQuery)
	if err != nil || offset < 0 {
		offset = 0
	}

	db := config.DB.Model(&model.MutasiStok{})
	layout := "2006-01-02"
	if startDate != "" && endDate != "" {
		if _, err := time.Parse(layout, startDate); err != nil {
			helper.Error(c, http.StatusBadRequest, "Format start_date salah (YYYY-MM-DD)", err.Error())
			return
		}
		if _, err := time.Parse(layout, endDate); err != nil {
			helper.Error(c, http.StatusBadRequest, "Format end_date salah (YYYY-MM-DD)", err.Error())
			return
		}
		db = db.Where("created_at BETWEEN ? AND ?", startDate+" 00:00:00", endDate+" 23:59:59")
	}

	if err := db.Count(&total).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menghitung data", err.Error())
		return
	}
	if err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(data)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.SuccessPagination(c, http.StatusOK, "Berhasil ambil data Mutasi!", encrypted, limit, offset, int(total))
}

func GetMutasiStokByID(c *gin.Context) {
	id := c.Param("id")
	var mutasi model.MutasiStok
	if err := config.DB.First(&mutasi, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}
	encrypted, err := utils.EncryptAESJSON(mutasi)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Mutasi!", encrypted)
}

func DeleteMutasiStok(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&model.MutasiStok{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func TerimaMutasiStok(c *gin.Context) {
	id := c.Param("id")
	user_id := c.Param("user_id")
	tx := config.DB.Begin() // Mulai transaksi DB

	var mutasi model.MutasiStok
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&mutasi, "id = ?", id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Mutasi tidak ditemukan"})
		return
	}

	if mutasi.Status != "PENDING" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mutasi sudah diproses"})
		return
	}

	now := time.Now()
	verifiedBy := user_id
	// Update status mutasi
	mutasi.Status = "DITERIMA"
	mutasi.TanggalVerifikasi = &now
	mutasi.TanggalDiterima = &now
	mutasi.VerifiedBy = &uuid.UUID{}
	*mutasi.VerifiedBy = uuid.MustParse(verifiedBy)

	if err := tx.Save(&mutasi).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update status mutasi"})
		return
	}

	// Update atau buat stok gudang tujuan
	var stok model.StokGudang
	err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("gudang_id = ? AND produk_id = ?", mutasi.GudangTujuanID, mutasi.ProdukID).
		First(&stok).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		stok = model.StokGudang{
			ID:        uuid.New(),
			GudangID:  mutasi.GudangTujuanID,
			ProdukID:  mutasi.ProdukID,
			Jumlah:    mutasi.Jumlah,
			UpdatedBy: uuid.MustParse(verifiedBy),
		}
		err = tx.Create(&stok).Error
	} else if err == nil {
		stok.Jumlah += mutasi.Jumlah
		stok.UpdatedBy = uuid.MustParse(verifiedBy)
		err = tx.Save(&stok).Error
	}

	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update stok gudang tujuan"})
		return
	}

	// Catat log stok masuk
	log := model.LogStok{
		ID:           uuid.New(),
		GudangID:     mutasi.GudangTujuanID,
		ProdukID:     mutasi.ProdukID,
		MutasiStokID: &mutasi.ID,
		Tanggal:      now,
		Jumlah:       mutasi.Jumlah,
		Tipe:         "MASUK_MUTASI",
		IsApproved:   true,
		Keterangan:   fmt.Sprintf("Diterima dari Gudang %s", mutasi.GudangAsalID),
		CreatedBy:    uuid.MustParse(verifiedBy),
	}

	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat log stok"})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"message": "Mutasi stok berhasil diterima dan stok ditambahkan"})
}

type TolakMutasiInput struct {
	Alasan string `json:"alasan" binding:"required"`
}

func TolakMutasiStok(c *gin.Context) {
	id := c.Param("id")
	var input TolakMutasiInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Alasan penolakan wajib diisi"})
		return
	}

	var mutasi model.MutasiStok
	if err := config.DB.First(&mutasi, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mutasi tidak ditemukan"})
		return
	}

	if mutasi.Status != "PENDING" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mutasi sudah diproses"})
		return
	}

	now := time.Now()
	verifiedBy := c.GetString("user_id")

	mutasi.Status = "DITOLAK"
	mutasi.AlasanPenolakan = input.Alasan
	mutasi.TanggalVerifikasi = &now
	mutasi.VerifiedBy = &uuid.UUID{}
	*mutasi.VerifiedBy = uuid.MustParse(verifiedBy)

	if err := config.DB.Save(&mutasi).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menolak mutasi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mutasi stok ditolak"})
}
func GenerateKodeMutasi() string {
	date := time.Now().Format("20060102")
	var count int64
	config.DB.Model(&model.MutasiStok{}).Where("to_char(created_at, 'YYYYMMDD') = ?", date).Count(&count)

	return "MUT-" + date + "-" + formatSequence(count+1)
}

func formatSequence(n int64) string {
	return fmt.Sprintf("%04d", n)
}
