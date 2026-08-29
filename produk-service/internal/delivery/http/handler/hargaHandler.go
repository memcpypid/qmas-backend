package handler

import (
	"net/http"
	"produk-service/internal/dto"
	"produk-service/internal/service"
	"produk-service/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type HargaHandler struct {
	svc    service.HargaService
	logger *zap.Logger
}

func NewHargaHandler(svc service.HargaService, logger *zap.Logger) *HargaHandler {
	return &HargaHandler{svc: svc, logger: logger}
}
func (h *HargaHandler) InternalGetPricesByCategory(c *gin.Context) {
	var req struct {
		Category string   `json:"category" binding:"required"`
		IDs      []string `json:"ids" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	prices, err := h.svc.GetPricesByCategory(req.Category, req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": prices})
}

// ===== KategoriHarga =====

func (h *HargaHandler) GetAllKategoriHarga(c *gin.Context) {
	list, err := h.svc.GetAllKategoriHarga()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromKategoriHargaList(list))
}

func (h *HargaHandler) GetKategoriHargaByID(c *gin.Context) {
	k, err := h.svc.GetKategoriHargaByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromKategoriHarga(k))
}

func (h *HargaHandler) CreateKategoriHarga(c *gin.Context) {
	var req struct {
		Nama      string `json:"nama" binding:"required"`
		Kode      string `json:"kode" binding:"required"`
		Deskripsi string `json:"deskripsi"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	k, err := h.svc.CreateKategoriHarga(service.CreateKategoriHargaInput{
		Nama: req.Nama, Kode: req.Kode, Deskripsi: req.Deskripsi,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Berhasil!", dto.FromKategoriHarga(k))
}

func (h *HargaHandler) UpdateKategoriHarga(c *gin.Context) {
	var req struct {
		Nama      string `json:"nama" binding:"required"`
		Kode      string `json:"kode" binding:"required"`
		Deskripsi string `json:"deskripsi"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	k, err := h.svc.UpdateKategoriHarga(c.Param("id"), service.CreateKategoriHargaInput{
		Nama: req.Nama, Kode: req.Kode, Deskripsi: req.Deskripsi,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromKategoriHarga(k))
}

func (h *HargaHandler) DeleteKategoriHarga(c *gin.Context) {
	if err := h.svc.DeleteKategoriHarga(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil dihapus!", nil)
}

// ===== HargaKategori =====

func (h *HargaHandler) GetAllHargaKategori(c *gin.Context) {
	role := c.GetString("role")
	gudangID := c.Query("gudang_id")

	var hargaDefault *bool
	if role == "admin_marketing" {
		t := true
		hargaDefault = &t
	} else if gudangID != "" {
		f := false
		hargaDefault = &f
	}

	list, err := h.svc.GetAllHargaKategori(hargaDefault, gudangID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromHargaKategoriList(list))
}

func (h *HargaHandler) GetHargaKategoriByID(c *gin.Context) {
	hk, err := h.svc.GetHargaKategoriByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromHargaKategori(hk))
}

func (h *HargaHandler) GetHargaByKategoriAndProduk(c *gin.Context) {
	hk, err := h.svc.GetHargaByKategoriAndProduk(c.Param("id"), c.Param("produk_id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", gin.H{"harga": hk.Harga})
}

func (h *HargaHandler) CreateHargaKategori(c *gin.Context) {
	var req struct {
		ProdukID   string  `json:"produk_id" binding:"required"`
		KategoriID string  `json:"kategori_id" binding:"required"`
		GudangID   string  `json:"gudang_id"`
		Harga      float64 `json:"harga" binding:"required"`
		Kode       string  `json:"kode" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	role := c.GetString("role")
	gudangID := req.GudangID
	if gudangID == "" {
		gudangID = c.Query("gudang_id")
	}
	hk, err := h.svc.CreateHargaKategori(service.CreateHargaKategoriInput{
		ProdukID: req.ProdukID, KategoriID: req.KategoriID, GudangID: gudangID,
		Harga: req.Harga, Kode: req.Kode, Role: role,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Gagal membuat", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Berhasil!", dto.FromHargaKategori(hk))
}

func (h *HargaHandler) UpdateHargaKategori(c *gin.Context) {
	var req struct {
		ProdukID   string  `json:"produk_id" binding:"required"`
		KategoriID string  `json:"kategori_id" binding:"required"`
		GudangID   string  `json:"gudang_id"`
		Harga      float64 `json:"harga" binding:"required"`
		Kode       string  `json:"kode" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	role := c.GetString("role")
	gudangID := req.GudangID
	if gudangID == "" {
		gudangID = c.Query("gudang_id")
	}
	hk, err := h.svc.UpdateHargaKategori(c.Param("id"), service.CreateHargaKategoriInput{
		ProdukID: req.ProdukID, KategoriID: req.KategoriID, GudangID: gudangID,
		Harga: req.Harga, Kode: req.Kode, Role: role,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromHargaKategori(hk))
}

func (h *HargaHandler) DeleteHargaKategori(c *gin.Context) {
	if err := h.svc.DeleteHargaKategori(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil dihapus!", nil)
}
