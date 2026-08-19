package handler

import (
	"net/http"
	"order-service/internal/service"
	"order-service/internal/utils"
	"order-service/pkg/response"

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
	encrypted, _ := utils.EncryptAESJSON(k)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *KeranjangHandler) AddItem(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req struct {
		GudangID string  `json:"gudang_id" binding:"required"`
		ProdukID string  `json:"produk_id" binding:"required"`
		Quantity int     `json:"quantity" binding:"required"`
		Harga    float64 `json:"harga" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	produkID, _ := uuid.Parse(req.ProdukID)
	if err := h.svc.AddItem(userID.(string), req.GudangID, service.KeranjangItemInput{
		ProdukID: produkID,
		Quantity: req.Quantity,
		Harga:    req.Harga,
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menambah item", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Item berhasil ditambahkan!", nil)
}

func (h *KeranjangHandler) UpdateItem(c *gin.Context) {
	var req struct {
		Quantity int `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.UpdateItem(c.Param("id"), req.Quantity); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update item", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Item berhasil diupdate!", nil)
}

func (h *KeranjangHandler) RemoveItem(c *gin.Context) {
	if err := h.svc.RemoveItem(c.Param("id")); err != nil {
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
