package handler

import (
	"cart-service/internal/dto"
	"cart-service/internal/service"
	"cart-service/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type KeranjangHandler struct {
	svc    service.KeranjangService
	logger *zap.Logger
}

func NewKeranjangHandler(svc service.KeranjangService, logger *zap.Logger) *KeranjangHandler {
	return &KeranjangHandler{svc: svc, logger: logger}
}

func (h *KeranjangHandler) GetKeranjang(c *gin.Context) {
	userID, _ := c.Get("userID")
	gudangID := c.Query("gudang_id")
	k, err := h.svc.GetKeranjang(userID.(string), gudangID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Keranjang tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromKeranjang(k))
}

func (h *KeranjangHandler) GetAllKeranjang(c *gin.Context) {
	userID, _ := c.Get("userID")
	list, err := h.svc.GetAllKeranjang(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil keranjang", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromKeranjangList(list))
}

func (h *KeranjangHandler) AddItem(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req struct {
		GudangID string `json:"gudang_id" binding:"required"`
		ProdukID string `json:"produk_id" binding:"required"`
		Quantity int    `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	produkID, err := uuid.Parse(req.ProdukID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "produk_id tidak valid", err.Error())
		return
	}
	if _, err := uuid.Parse(req.GudangID); err != nil {
		response.Error(c, http.StatusBadRequest, "gudang_id tidak valid", err.Error())
		return
	}
	if req.Quantity <= 0 {
		response.Error(c, http.StatusBadRequest, "quantity harus lebih dari 0", "")
		return
	}
	if err := h.svc.AddItem(userID.(string), req.GudangID, service.KeranjangItemInput{
		ProdukID: produkID,
		Quantity: req.Quantity,
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menambah item", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Item berhasil ditambahkan!", nil)
}

func (h *KeranjangHandler) UpdateItem(c *gin.Context) {
	userID := c.GetString("userID")
	var req struct {
		Quantity int `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.UpdateItem(c.Param("id"), userID, req.Quantity); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update item", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Item berhasil diupdate!", nil)
}

func (h *KeranjangHandler) RemoveItem(c *gin.Context) {
	userID := c.GetString("userID")
	if err := h.svc.RemoveItem(c.Param("id"), userID); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus item", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Item berhasil dihapus!", nil)
}

func (h *KeranjangHandler) ClearKeranjang(c *gin.Context) {
	userID, _ := c.Get("userID")
	gudangID := c.Query("gudang_id")
	if err := h.svc.ClearKeranjang(userID.(string), gudangID); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengosongkan keranjang", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Keranjang berhasil dikosongkan!", nil)
}

func (h *KeranjangHandler) GetKeranjangCount(c *gin.Context) {
	userID, _ := c.Get("userID")
	count, err := h.svc.GetCountByUser(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghitung keranjang", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", gin.H{"count": count})
}
