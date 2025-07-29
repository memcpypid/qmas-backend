package controller

import (
	"fmt"
	"net/http"
	"stok-service/helper"
	"stok-service/model"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var input struct {
	ProdukID       uuid.UUID `json:"produk_id"`
	GudangTujuanID uuid.UUID `json:"gudang_tujuan_id"`
	Jumlah         int       `json:"jumlah"`
	Catatan        string    `json:"catatan"`
}

func CreateMutasiStok(c *gin.Context) {

	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Form Input Tidak Valid", err.Error())
		return
	}
	userID, exists := string(c.Get("userID"))
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}

	gudangAsalID := middleware.GetGudangID(c)
	kodeMutasi := helper.GenerateKodeMutasi()

	mutasi := model.MutasiStok{
		ID:             uuid.New(),
		KodeMutasi:     kodeMutasi,
		ProdukID:       input.ProdukID,
		GudangAsalID:   gudangAsalID,
		GudangTujuanID: input.GudangTujuanID,
		Jumlah:         input.Jumlah,
		Catatan:        input.Catatan,
		Status:         model.StatusPending,
		CreatedBy:      uuid.MustParse(userID),
	}

	if err := database.DB.Create(&mutasi).Error; err != nil {
		response.InternalError(c, "Gagal menyimpan mutasi", err)
		return
	}

	// Buat Log MUTASI_KELUAR
	log := model.LogStok{
		ID:           uuid.New(),
		GudangID:     gudangAsalID,
		ProdukID:     input.ProdukID,
		MutasiStokID: &mutasi.ID,
		Jumlah:       -input.Jumlah,
		Tipe:         model.LogMutasiKeluar,
		Tanggal:      time.Now(),
		Keterangan:   fmt.Sprintf("Mutasi keluar ke Gudang %s", input.GudangTujuanID),
		CreatedBy:    userID,
	}

	database.DB.Create(&log)

	response.Created(c, "Permintaan mutasi berhasil dibuat", mutasi)
}
func VerifikasiMutasi(c *gin.Context) {
	mutasiID := c.Param("id")
	var input struct {
		Status  string `json:"status"` // DITERIMA / DITOLAK
		Catatan string `json:"catatan"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Input tidak valid", err)
		return
	}

	var mutasi model.MutasiStok
	if err := database.DB.First(&mutasi, "id = ?", mutasiID).Error; err != nil {
		response.NotFound(c, "Mutasi tidak ditemukan", err)
		return
	}

	if mutasi.Status != model.StatusPending {
		response.BadRequest(c, "Mutasi sudah diverifikasi", nil)
		return
	}

	userID := middleware.GetUserID(c)
	now := time.Now()

	if input.Status == model.StatusDiterima {
		// Tambahkan ke Stok Gudang Tujuan
		var stok model.StokGudang
		if err := database.DB.Where("gudang_id = ? AND produk_id = ?", mutasi.GudangTujuanID, mutasi.ProdukID).First(&stok).Error; err != nil {
			// insert baru jika belum ada
			stok = model.StokGudang{
				ID:        uuid.New(),
				GudangID:  mutasi.GudangTujuanID,
				ProdukID:  mutasi.ProdukID,
				Jumlah:    mutasi.Jumlah,
				CreatedAt: now,
				UpdatedBy: userID,
			}
			database.DB.Create(&stok)
		} else {
			stok.Jumlah += mutasi.Jumlah
			stok.UpdatedAt = now
			stok.UpdatedBy = userID
			database.DB.Save(&stok)
		}

		// Log MUTASI_MASUK
		log := model.LogStok{
			ID:           uuid.New(),
			GudangID:     mutasi.GudangTujuanID,
			ProdukID:     mutasi.ProdukID,
			MutasiStokID: &mutasi.ID,
			Tipe:         model.LogMutasiMasuk,
			Jumlah:       mutasi.Jumlah,
			Tanggal:      now,
			Keterangan:   fmt.Sprintf("Mutasi dari Gudang %s", mutasi.GudangAsalID),
			CreatedBy:    userID,
		}
		database.DB.Create(&log)
	}

	mutasi.Status = input.Status
	mutasi.VerifiedBy = &userID
	mutasi.TanggalVerifikasi = &now
	mutasi.Catatan = input.Catatan
	database.DB.Save(&mutasi)

	response.Success(c, "Mutasi berhasil diverifikasi", mutasi)
}
