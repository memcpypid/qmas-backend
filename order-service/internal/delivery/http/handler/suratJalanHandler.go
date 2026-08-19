package handler

import (
	"net/http"
	"order-service/internal/service"
	"order-service/internal/utils"
	"order-service/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SuratJalanHandler struct {
	svc    service.SuratJalanService
	logger *zap.Logger
}

func NewSuratJalanHandler(svc service.SuratJalanService, logger *zap.Logger) *SuratJalanHandler {
	return &SuratJalanHandler{svc: svc, logger: logger}
}

func (h *SuratJalanHandler) GetAllSuratJalan(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.GetAll(limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(list)
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", enc, limit, offset, int(total))
}

func (h *SuratJalanHandler) GetSuratJalanByID(c *gin.Context) {
	sj, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Surat jalan tidak ditemukan", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(sj)
	response.Success(c, http.StatusOK, "Berhasil!", enc)
}

func (h *SuratJalanHandler) GetSuratJalanByPO(c *gin.Context) {
	list, err := h.svc.GetByPOID(c.Param("po_id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", enc)
}

func (h *SuratJalanHandler) CreateSuratJalan(c *gin.Context) {
	var req struct {
		NomorSurat       string  `json:"nomor_surat" binding:"required"`
		Tanggal          string  `json:"tanggal" binding:"required"`
		POID             string  `json:"po_id" binding:"required"`
		Customer         string  `json:"customer" binding:"required"`
		Alamat           string  `json:"alamat"`
		Telepon          string  `json:"telepon"`
		Keuangan         *string `json:"keuangan"`
		Logistik         *string `json:"logistik"`
		Driver           *string `json:"driver"`
		CustomerPenerima *string `json:"customer_penerima"`
		Items            []struct {
			ProdukID   string `json:"produk_id" binding:"required"`
			Jumlah     int    `json:"jumlah" binding:"required"`
			Satuan     string `json:"satuan"`
			Keterangan string `json:"keterangan"`
		} `json:"items" binding:"required,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	userID, _ := c.Get("userID")

	items := make([]service.CreateSuratJalanItemInput, len(req.Items))
	for i, it := range req.Items {
		items[i] = service.CreateSuratJalanItemInput{
			ProdukID: it.ProdukID, Jumlah: it.Jumlah,
			Satuan: it.Satuan, Keterangan: it.Keterangan,
		}
	}
	sj, err := h.svc.Create(service.CreateSuratJalanInput{
		NomorSurat: req.NomorSurat, Tanggal: req.Tanggal,
		POID: req.POID, Customer: req.Customer, Alamat: req.Alamat,
		Telepon: req.Telepon, DibuatOlehID: userID.(string),
		Keuangan: req.Keuangan, Logistik: req.Logistik,
		Driver: req.Driver, CustomerPenerima: req.CustomerPenerima,
		Items: items,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat surat jalan", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(sj)
	response.Success(c, http.StatusCreated, "Surat jalan berhasil dibuat!", enc)
}

func (h *SuratJalanHandler) UpdateSuratJalan(c *gin.Context) {
	var req struct {
		NomorSurat       string  `json:"nomor_surat" binding:"required"`
		Tanggal          string  `json:"tanggal" binding:"required"`
		POID             string  `json:"po_id" binding:"required"`
		Customer         string  `json:"customer" binding:"required"`
		Alamat           string  `json:"alamat"`
		Telepon          string  `json:"telepon"`
		Keuangan         *string `json:"keuangan"`
		Logistik         *string `json:"logistik"`
		Driver           *string `json:"driver"`
		CustomerPenerima *string `json:"customer_penerima"`
		Items            []struct {
			ProdukID   string `json:"produk_id" binding:"required"`
			Jumlah     int    `json:"jumlah" binding:"required"`
			Satuan     string `json:"satuan"`
			Keterangan string `json:"keterangan"`
		} `json:"items" binding:"required,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	userID, _ := c.Get("userID")

	items := make([]service.CreateSuratJalanItemInput, len(req.Items))
	for i, it := range req.Items {
		items[i] = service.CreateSuratJalanItemInput{
			ProdukID: it.ProdukID, Jumlah: it.Jumlah,
			Satuan: it.Satuan, Keterangan: it.Keterangan,
		}
	}
	sj, err := h.svc.Update(c.Param("id"), service.CreateSuratJalanInput{
		NomorSurat: req.NomorSurat, Tanggal: req.Tanggal,
		POID: req.POID, Customer: req.Customer, Alamat: req.Alamat,
		Telepon: req.Telepon, DibuatOlehID: userID.(string),
		Keuangan: req.Keuangan, Logistik: req.Logistik,
		Driver: req.Driver, CustomerPenerima: req.CustomerPenerima,
		Items: items,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update surat jalan", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(sj)
	response.Success(c, http.StatusOK, "Surat jalan berhasil diperbarui!", enc)
}

func (h *SuratJalanHandler) DeleteSuratJalan(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Surat jalan berhasil dihapus!", nil)
}

func (h *SuratJalanHandler) GetListSuratJalan(c *gin.Context) {
	userID, _ := c.Get("userID")
	list, err := h.svc.GetByUser(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil daftar surat jalan", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", enc)
}
