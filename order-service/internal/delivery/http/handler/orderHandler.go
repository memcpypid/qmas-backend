package handler

import (
	"fmt"
	"net/http"
	"order-service/internal/service"
	"order-service/internal/utils"
	"order-service/pkg/response"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type OrderHandler struct {
	svc    service.OrderService
	logger *zap.Logger
}

func NewOrderHandler(svc service.OrderService, logger *zap.Logger) *OrderHandler {
	return &OrderHandler{svc: svc, logger: logger}
}

func (h *OrderHandler) GetAllOrder(c *gin.Context) {
	userID := c.Query("user_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	list, total, err := h.svc.GetAll(userID, limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", encrypted, limit, offset, int(total))
}

func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	o, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Order tidak ditemukan", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(o)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req struct {
		DataUserID  string `json:"data_user_id" binding:"required"`
		AlamatID    string `json:"alamat_id" binding:"required"`
		Items       []struct {
			ProdukID string  `json:"produk_id" binding:"required"`
			GudangID string  `json:"gudang_id" binding:"required"`
			Jumlah   int     `json:"jumlah" binding:"required"`
			Harga    float64 `json:"harga" binding:"required"`
		} `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}

	dataUserID, _ := uuid.Parse(req.DataUserID)
	alamatID, _ := uuid.Parse(req.AlamatID)
	nomorFaktur := fmt.Sprintf("INV-%s-%d", userID, time.Now().UnixNano())

	var items []service.OrderItemInput
	for _, it := range req.Items {
		produkID, _ := uuid.Parse(it.ProdukID)
		gudangID, _ := uuid.Parse(it.GudangID)
		items = append(items, service.OrderItemInput{
			ProdukID: produkID,
			GudangID: gudangID,
			Jumlah:   it.Jumlah,
			Harga:    it.Harga,
		})
	}

	order, err := h.svc.CreateOrder(service.CreateOrderInput{
		DataUserID:  dataUserID,
		AlamatID:    alamatID,
		NomorFaktur: nomorFaktur,
		Items:       items,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat order", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(order)
	response.Success(c, http.StatusCreated, "Order berhasil dibuat!", encrypted)
}

func (h *OrderHandler) UpdateStatusOrder(c *gin.Context) {
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.UpdateStatus(c.Param("id"), req.Status); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update status", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Status berhasil diupdate!", nil)
}

func (h *OrderHandler) DeleteOrder(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus order", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Order berhasil dihapus!", nil)
}

func (h *OrderHandler) GetOrdersByUser(c *gin.Context) {
	userID, _ := c.Get("userID")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.GetOrdersByUser(userID.(string), limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data order", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", encrypted, limit, offset, int(total))
}

func (h *OrderHandler) GetOrdersByGudangAdmin(c *gin.Context) {
	userID, _ := c.Get("userID")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.GetOrdersByGudangAdmin(userID.(string), limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data order", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", encrypted, limit, offset, int(total))
}

func (h *OrderHandler) CountOrdersByUser(c *gin.Context) {
	userID, _ := c.Get("userID")
	count, err := h.svc.CountOrdersByUser(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghitung order", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", gin.H{"count": count})
}

func (h *OrderHandler) UpdateStatusOrderAdmin(c *gin.Context) {
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.UpdateStatus(c.Param("id"), req.Status); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update status", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Status berhasil diupdate!", nil)
}

func (h *OrderHandler) UpdateHargaItems(c *gin.Context) {
	var req struct {
		Items []struct {
			ItemID string  `json:"item_id" binding:"required"`
			Harga  float64 `json:"harga" binding:"required"`
		} `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	var inputs []service.UpdateHargaItemInput
	for _, it := range req.Items {
		inputs = append(inputs, service.UpdateHargaItemInput{ItemID: it.ItemID, Harga: it.Harga})
	}
	if err := h.svc.UpdateHargaItems(c.Param("id"), inputs); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update harga item", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Harga item berhasil diupdate!", nil)
}

// suppress unused import warnings
var _ = fmt.Sprintf
var _ = time.Now

func (h *OrderHandler) GetAlamatByUser(c *gin.Context) {
	list, err := h.svc.GetAlamatByUser(c.Param("user_id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil alamat", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *OrderHandler) CreateAlamat(c *gin.Context) {
	var req struct {
		UserDataID string   `json:"user_data_id" binding:"required"`
		Label      string   `json:"label" binding:"required"`
		Detail     string   `json:"detail" binding:"required"`
		IsDefault  bool     `json:"is_default"`
		DaerahID   string   `json:"daerah_id" binding:"required"`
		WilayahID  string   `json:"wilayah_id" binding:"required"`
		Latitude   *float64 `json:"latitude"`
		Longitude  *float64 `json:"longitude"`
		FotoAlamat *string  `json:"foto_alamat"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	userDataID, _ := uuid.Parse(req.UserDataID)
	daerahID, _ := uuid.Parse(req.DaerahID)
	wilayahID, _ := uuid.Parse(req.WilayahID)

	a, err := h.svc.CreateAlamat(service.CreateAlamatInput{
		UserDataID: userDataID,
		Label:      req.Label,
		Detail:     req.Detail,
		IsDefault:  req.IsDefault,
		DaerahID:   daerahID,
		WilayahID:  wilayahID,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		FotoAlamat: req.FotoAlamat,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat alamat", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(a)
	response.Success(c, http.StatusCreated, "Alamat berhasil ditambahkan!", encrypted)
}

func (h *OrderHandler) UpdateAlamat(c *gin.Context) {
	var req struct {
		Label      string   `json:"label"`
		Detail     string   `json:"detail"`
		IsDefault  bool     `json:"is_default"`
		DaerahID   string   `json:"daerah_id"`
		WilayahID  string   `json:"wilayah_id"`
		Latitude   *float64 `json:"latitude"`
		Longitude  *float64 `json:"longitude"`
		FotoAlamat *string  `json:"foto_alamat"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	daerahID, _ := uuid.Parse(req.DaerahID)
	wilayahID, _ := uuid.Parse(req.WilayahID)
	if err := h.svc.UpdateAlamat(c.Param("id"), service.CreateAlamatInput{
		Label: req.Label, Detail: req.Detail, IsDefault: req.IsDefault,
		DaerahID: daerahID, WilayahID: wilayahID,
		Latitude: req.Latitude, Longitude: req.Longitude, FotoAlamat: req.FotoAlamat,
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update alamat", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Alamat berhasil diupdate!", nil)
}

func (h *OrderHandler) DeleteAlamat(c *gin.Context) {
	if err := h.svc.DeleteAlamat(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus alamat", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Alamat berhasil dihapus!", nil)
}
