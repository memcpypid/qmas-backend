package handler

import (
	"net/http"
	"time"

	"stok-service/internal/dto"
	"stok-service/internal/service"
	"stok-service/internal/utils"
	"stok-service/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type StokHandler struct {
	svc    service.StokService
	logger *zap.Logger
}

func NewStokHandler(svc service.StokService, logger *zap.Logger) *StokHandler {
	return &StokHandler{svc: svc, logger: logger}
}

func (h *StokHandler) CreateStokMasuk(c *gin.Context) {
	userID := c.GetString("UserID")
	var req dto.CreateStokMasukRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}

	result, err := h.svc.CreateStokMasuk(dto.CreateStokMasukInput{
		GudangID:       req.GudangID,
		ProdukID:       req.ProdukID,
		Tanggal:        req.Tanggal,
		Tipe:           req.Tipe,
		Jumlah:         req.Jumlah,
		StokAkhirRusak: req.StokAkhirRusak,
		Keterangan:     req.Keterangan,
		UserID:         userID,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), err.Error())
		return
	}

	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Stok masuk dicatat", encrypted)
}

func (h *StokHandler) CreateStokKeluar(c *gin.Context) {
	userID := c.GetString("UserID")
	var req dto.CreateStokKeluarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}

	result, err := h.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
		GudangID:   req.GudangID,
		ProdukID:   req.ProdukID,
		Tanggal:    req.Tanggal,
		Tipe:       req.Tipe,
		Jumlah:     req.Jumlah,
		Keterangan: req.Keterangan,
		UserID:     userID,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), err.Error())
		return
	}

	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Stok keluar dicatat", encrypted)
}

func (h *StokHandler) GetStokGudang(c *gin.Context) {
	userID := c.GetString("UserID")
	tanggal := time.Now()
	if dp := c.Query("tanggal"); dp != "" {
		t, err := time.Parse("2006-01-02", dp)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
			return
		}
		tanggal = t
	}

	results, err := h.svc.GetStokGudang(dto.GetStokGudangInput{UserID: userID, Tanggal: tanggal})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok", err.Error())
		return
	}

	encrypted, err := utils.EncryptAESJSON(results)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil data stok", encrypted)
}

func (h *StokHandler) GetAllStokProdukGudang(c *gin.Context) {
	userID := c.GetString("UserID")
	results, err := h.svc.GetAllStokProdukGudang(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok", err.Error())
		return
	}
	if results == nil {
		results = []dto.StokGudangResult{}
	}

	encrypted, err := utils.EncryptAESJSON(results)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil data produk dan stok", encrypted)
}

func (h *StokHandler) GetStokProdukGudangTerbaru(c *gin.Context) {
	userID := c.GetString("UserID")
	results, err := h.svc.GetStokProdukGudangTerbaru(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok", err.Error())
		return
	}
	if results == nil {
		results = []dto.StokGudangResult{}
	}

	encrypted, err := utils.EncryptAESJSON(results)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil data stok terakhir hari ini", encrypted)
}

func (h *StokHandler) GetStokMasuk(c *gin.Context) {
	userID := c.GetString("UserID")
	tanggal := time.Now()
	if dp := c.Query("tanggal"); dp != "" {
		t, err := time.Parse("2006-01-02", dp)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
			return
		}
		tanggal = t
	}

	results, err := h.svc.GetStokMasuk(userID, tanggal)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil stok masuk", err.Error())
		return
	}
	if results == nil {
		results = []dto.StokGudangResult{}
	}

	encrypted, err := utils.EncryptAESJSON(results)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil stok masuk", encrypted)
}

func (h *StokHandler) GetStokKeluar(c *gin.Context) {
	userID := c.GetString("UserID")
	tanggal := time.Now()
	if dp := c.Query("tanggal"); dp != "" {
		t, err := time.Parse("2006-01-02", dp)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "Format tanggal salah", err.Error())
			return
		}
		tanggal = t
	}

	results, err := h.svc.GetStokKeluar(userID, tanggal)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil stok keluar", err.Error())
		return
	}
	if results == nil {
		results = []dto.StokGudangResult{}
	}

	encrypted, err := utils.EncryptAESJSON(results)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil stok keluar", encrypted)
}
