package handler

import (
	"net/http"
	"order-service/internal/service"
	"order-service/internal/utils"
	"order-service/pkg/response"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type PembayaranHandler struct {
	svc       service.PembayaranService
	metodeSvc service.MetodeService
	logger    *zap.Logger
}

func NewPembayaranHandler(svc service.PembayaranService, metodeSvc service.MetodeService, logger *zap.Logger) *PembayaranHandler {
	return &PembayaranHandler{svc: svc, metodeSvc: metodeSvc, logger: logger}
}

func (h *PembayaranHandler) GetPembayaranByOrder(c *gin.Context) {
	p, err := h.svc.GetByOrderID(c.Param("order_id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Pembayaran tidak ditemukan", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(p)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *PembayaranHandler) CreatePembayaran(c *gin.Context) {
	var req struct {
		OrderID          string     `json:"order_id" binding:"required"`
		NomorInvoice     string     `json:"nomor_invoice" binding:"required"`
		Tipe             string     `json:"tipe" binding:"required"`
		TotalPembayaran  float64    `json:"total_bayar" binding:"required"`
		JumlahPembayaran float64    `json:"jumlah_bayar" binding:"required"`
		JatuhTempo       *time.Time `json:"jatuh_tempo"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	orderID, _ := uuid.Parse(req.OrderID)
	p, err := h.svc.CreatePembayaran(service.CreatePembayaranInput{
		OrderID:          orderID,
		NomorInvoice:     req.NomorInvoice,
		Tipe:             req.Tipe,
		TotalPembayaran:  req.TotalPembayaran,
		JumlahPembayaran: req.JumlahPembayaran,
		JatuhTempo:       req.JatuhTempo,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat pembayaran", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(p)
	response.Success(c, http.StatusCreated, "Pembayaran berhasil dibuat!", encrypted)
}

func (h *PembayaranHandler) BayarCicilan(c *gin.Context) {
	var req struct {
		DetailMetodeID string    `json:"detail_metode_id" binding:"required"`
		JumlahBayar    float64   `json:"jumlah_bayar" binding:"required"`
		BuktiBayar     string    `json:"bukti_bayar"`
		TanggalBayar   time.Time `json:"tanggal_bayar" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	detailMetodeID, _ := uuid.Parse(req.DetailMetodeID)
	if err := h.svc.BayarCicilan(c.Param("id"), service.DetailBayarInput{
		DetailMetodeID: detailMetodeID,
		JumlahBayar:    req.JumlahBayar,
		BuktiBayar:     req.BuktiBayar,
		TanggalBayar:   req.TanggalBayar,
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mencatat pembayaran", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Pembayaran berhasil dicatat!", nil)
}

func (h *PembayaranHandler) UpdateStatusPembayaran(c *gin.Context) {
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
	response.Success(c, http.StatusOK, "Status pembayaran diupdate!", nil)
}

func (h *PembayaranHandler) GetAllMetode(c *gin.Context) {
	list, err := h.metodeSvc.GetAll()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil metode", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *PembayaranHandler) CreateMetode(c *gin.Context) {
	var req struct {
		Nama     string `json:"nama" binding:"required"`
		Tipe     string `json:"tipe" binding:"required"`
		IsActive bool   `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	m, err := h.metodeSvc.Create(service.CreateMetodeInput{Nama: req.Nama, Tipe: req.Tipe, IsActive: req.IsActive})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat metode", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(m)
	response.Success(c, http.StatusCreated, "Metode berhasil dibuat!", encrypted)
}

func (h *PembayaranHandler) UpdateMetode(c *gin.Context) {
	var req struct {
		Nama     string `json:"nama"`
		Tipe     string `json:"tipe"`
		IsActive bool   `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.metodeSvc.Update(c.Param("id"), service.CreateMetodeInput{Nama: req.Nama, Tipe: req.Tipe, IsActive: req.IsActive}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update metode", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Metode berhasil diupdate!", nil)
}

func (h *PembayaranHandler) DeleteMetode(c *gin.Context) {
	if err := h.metodeSvc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus metode", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Metode berhasil dihapus!", nil)
}

func (h *PembayaranHandler) CreateDetailMetode(c *gin.Context) {
	var req struct {
		Label     string `json:"label" binding:"required"`
		Value     string `json:"value" binding:"required"`
		IsPrimary bool   `json:"is_primary"`
		Url       string `json:"url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	d, err := h.metodeSvc.CreateDetail(c.Param("id"), service.CreateDetailMetodeInput{
		Label: req.Label, Value: req.Value, IsPrimary: req.IsPrimary, Url: req.Url,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menambah detail", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(d)
	response.Success(c, http.StatusCreated, "Detail metode berhasil ditambahkan!", encrypted)
}

func (h *PembayaranHandler) DeleteDetailMetode(c *gin.Context) {
	if err := h.metodeSvc.DeleteDetail(c.Param("detail_id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus detail", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Detail berhasil dihapus!", nil)
}

func (h *PembayaranHandler) GetMetodePembayaranByID(c *gin.Context) {
	m, err := h.metodeSvc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Metode pembayaran tidak ditemukan", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(m)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *PembayaranHandler) GetMetodePembayaranAktif(c *gin.Context) {
	list, err := h.metodeSvc.GetAktif()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil metode aktif", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *PembayaranHandler) ListDetailMetodePembayaran(c *gin.Context) {
	list, err := h.metodeSvc.ListDetailByMetode(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil detail metode", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *PembayaranHandler) UpdateDetailMetodePembayaran(c *gin.Context) {
	var req struct {
		Label     string `json:"label"`
		Value     string `json:"value"`
		IsPrimary bool   `json:"is_primary"`
		Url       string `json:"url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.metodeSvc.UpdateDetail(c.Param("detail_id"), service.CreateDetailMetodeInput{
		Label: req.Label, Value: req.Value, IsPrimary: req.IsPrimary, Url: req.Url,
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update detail", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Detail berhasil diupdate!", nil)
}
