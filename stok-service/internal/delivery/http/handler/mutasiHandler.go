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

type MutasiHandler struct {
	svc    service.MutasiService
	logger *zap.Logger
}

func NewMutasiHandler(svc service.MutasiService, logger *zap.Logger) *MutasiHandler {
	return &MutasiHandler{svc: svc, logger: logger}
}

func (h *MutasiHandler) CreateMutasiStok(c *gin.Context) {
	userID := c.GetString("UserID")
	var req dto.CreateMutasiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}

	result, err := h.svc.CreateMutasiStok(dto.CreateMutasiInput{
		ProdukID:          req.ProdukID,
		GudangAsalID:      req.GudangAsalID,
		GudangTujuanID:    req.GudangTujuanID,
		StokMasukHarianID: req.StokMasukHarianID,
		Jumlah:            req.Jumlah,
		Tanggal:           req.Tanggal,
		Keterangan:        req.Keterangan,
		UserID:            userID,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Mutasi stok berhasil dibuat", result)
}

func (h *MutasiHandler) TerimaMutasiStok(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("UserID")

	result, err := h.svc.TerimaMutasiStok(id, userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Mutasi berhasil diverifikasi", encrypted)
}

func (h *MutasiHandler) TolakMutasiStok(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("UserID")

	result, err := h.svc.TolakMutasiStok(id, userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Mutasi berhasil ditolak", encrypted)
}

func (h *MutasiHandler) ProsesMutasiStok(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("UserID")
	result, err := h.svc.ProsesMutasiStok(id, userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Mutasi berhasil diproses", encrypted)
}

func (h *MutasiHandler) KirimMutasiStok(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("UserID")
	result, err := h.svc.KirimMutasiStok(id, userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(result)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Mutasi berhasil dikirim", encrypted)
}

func (h *MutasiHandler) GetMutasiGudangMasuk(c *gin.Context) {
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

	results, err := h.svc.GetMutasiGudangMasuk(userID, tanggal)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil mutasi", err.Error())
		return
	}
	if results == nil {
		results = []dto.MutasiListResult{}
	}
	encrypted, err := utils.EncryptAESJSON(results)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil data mutasi gudang masuk", encrypted)
}

func (h *MutasiHandler) GetMutasiGudangKeluar(c *gin.Context) {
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

	results, err := h.svc.GetMutasiGudangKeluar(userID, tanggal)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil mutasi", err.Error())
		return
	}
	if results == nil {
		results = []dto.MutasiListResult{}
	}
	encrypted, err := utils.EncryptAESJSON(results)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal enkripsi data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil data mutasi gudang keluar", encrypted)
}
