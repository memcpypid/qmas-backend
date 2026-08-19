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

type PurchaseOrderHandler struct {
	svc    service.PurchaseOrderService
	logger *zap.Logger
}

func NewPurchaseOrderHandler(svc service.PurchaseOrderService, logger *zap.Logger) *PurchaseOrderHandler {
	return &PurchaseOrderHandler{svc: svc, logger: logger}
}

func (h *PurchaseOrderHandler) GetAllPO(c *gin.Context) {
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

func (h *PurchaseOrderHandler) GetPOByID(c *gin.Context) {
	po, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "PO tidak ditemukan", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(po)
	response.Success(c, http.StatusOK, "Berhasil!", enc)
}

func (h *PurchaseOrderHandler) CreatePO(c *gin.Context) {
	var req struct {
		NomorPO           string `json:"nomor_po" binding:"required"`
		NomorFaktur       string `json:"nomor_faktur"`
		GudangTujuanID    string `json:"gudang_tujuan_id" binding:"required"`
		Catatan           string `json:"catatan"`
		MOU               string `json:"mou" binding:"required"`
		Keterangan        string `json:"keterangan"`
		TanggalJatuhTempo *string `json:"tanggal_jatuh_tempo"`
		Items             []struct {
			ProdukID    string  `json:"produk_id" binding:"required"`
			Jumlah      int     `json:"jumlah" binding:"required,gt=0"`
			HargaSatuan float64 `json:"harga_satuan" binding:"required"`
			Diskon      *int    `json:"diskon"`
		} `json:"items" binding:"required,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	userID, _ := c.Get("userID")
	gudangAsal := c.GetHeader("X-Gudang-ID")

	items := make([]service.CreatePOItemInput, len(req.Items))
	for i, it := range req.Items {
		items[i] = service.CreatePOItemInput{
			ProdukID: it.ProdukID, Jumlah: it.Jumlah,
			HargaSatuan: it.HargaSatuan, Diskon: it.Diskon,
		}
	}
	po, err := h.svc.Create(service.CreatePOInput{
		NomorPO: req.NomorPO, NomorFaktur: req.NomorFaktur,
		GudangAsalID: gudangAsal, GudangTujuanID: req.GudangTujuanID,
		CreatedByID: userID.(string), Catatan: req.Catatan,
		MOU: req.MOU, Keterangan: req.Keterangan,
		TanggalJatuhTempo: req.TanggalJatuhTempo, Items: items,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat PO", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(po)
	response.Success(c, http.StatusCreated, "PO berhasil dibuat!", enc)
}

func (h *PurchaseOrderHandler) UpdatePO(c *gin.Context) {
	var req struct {
		NomorPO        string `json:"nomor_po" binding:"required"`
		NomorFaktur    string `json:"nomor_faktur"`
		GudangTujuanID string `json:"gudang_tujuan_id" binding:"required"`
		Catatan        string `json:"catatan"`
		MOU            string `json:"mou" binding:"required"`
		Keterangan     string `json:"keterangan"`
		Items          []struct {
			ProdukID    string  `json:"produk_id" binding:"required"`
			Jumlah      int     `json:"jumlah" binding:"required,gt=0"`
			HargaSatuan float64 `json:"harga_satuan" binding:"required"`
			Diskon      *int    `json:"diskon"`
		} `json:"items" binding:"required,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	userID, _ := c.Get("userID")
	gudangAsal := c.GetHeader("X-Gudang-ID")

	items := make([]service.CreatePOItemInput, len(req.Items))
	for i, it := range req.Items {
		items[i] = service.CreatePOItemInput{
			ProdukID: it.ProdukID, Jumlah: it.Jumlah,
			HargaSatuan: it.HargaSatuan, Diskon: it.Diskon,
		}
	}
	po, err := h.svc.Update(c.Param("id"), service.CreatePOInput{
		NomorPO: req.NomorPO, NomorFaktur: req.NomorFaktur,
		GudangAsalID: gudangAsal, GudangTujuanID: req.GudangTujuanID,
		CreatedByID: userID.(string), Catatan: req.Catatan,
		MOU: req.MOU, Keterangan: req.Keterangan, Items: items,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update PO", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(po)
	response.Success(c, http.StatusOK, "PO berhasil diperbarui!", enc)
}

func (h *PurchaseOrderHandler) UpdateStatusPO(c *gin.Context) {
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
	response.Success(c, http.StatusOK, "Status berhasil diperbarui!", nil)
}

func (h *PurchaseOrderHandler) UpdateFakturPO(c *gin.Context) {
	var req struct {
		NomorFaktur string `json:"nomor_faktur" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.UpdateFaktur(c.Param("id"), req.NomorFaktur); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update faktur", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Faktur berhasil diperbarui!", nil)
}

func (h *PurchaseOrderHandler) DeletePO(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "PO berhasil dihapus!", nil)
}

func (h *PurchaseOrderHandler) ListPOByUser(c *gin.Context) {
	userID, _ := c.Get("userID")
	list, err := h.svc.ListByUser(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil daftar PO", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", enc)
}

func (h *PurchaseOrderHandler) ProsesPO(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req struct {
		MOU               string `json:"mou" binding:"required"`
		TanggalJatuhTempo string `json:"tanggal_jatuh_tempo"`
		Catatan           string `json:"catatan"`
		Keterangan        string `json:"keterangan"`
		Items             []struct {
			ID     string `json:"id" binding:"required"`
			Diskon *int   `json:"diskon"`
		} `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	var items []service.ProsesPOItemInput
	for _, it := range req.Items {
		items = append(items, service.ProsesPOItemInput{ID: it.ID, Diskon: it.Diskon})
	}
	po, err := h.svc.ProsesPO(c.Param("id"), userID.(string), service.ProsesPOInput{
		MOU:               req.MOU,
		TanggalJatuhTempo: req.TanggalJatuhTempo,
		Catatan:           req.Catatan,
		Keterangan:        req.Keterangan,
		Items:             items,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Gagal proses PO", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(po)
	response.Success(c, http.StatusOK, "PO berhasil diproses!", enc)
}

func (h *PurchaseOrderHandler) TolakPO(c *gin.Context) {
	userID, _ := c.Get("userID")
	po, err := h.svc.TolakPO(c.Param("id"), userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menolak PO", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(po)
	response.Success(c, http.StatusOK, "PO berhasil ditolak!", enc)
}

func (h *PurchaseOrderHandler) KirimPO(c *gin.Context) {
	userID, _ := c.Get("userID")
	po, err := h.svc.KirimPO(c.Param("id"), userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengirim PO", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(po)
	response.Success(c, http.StatusOK, "PO berhasil dikirim!", enc)
}

func (h *PurchaseOrderHandler) TerimaPO(c *gin.Context) {
	userID, _ := c.Get("userID")
	po, err := h.svc.TerimaPO(c.Param("id"), userID.(string))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Gagal menerima PO", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(po)
	response.Success(c, http.StatusOK, "PO berhasil diterima! Stok telah diperbarui.", enc)
}

func (h *PurchaseOrderHandler) UpdateHargaItemPO(c *gin.Context) {
	var req []struct {
		ID          string  `json:"id" binding:"required"`
		HargaSatuan float64 `json:"harga_satuan" binding:"required"`
		Jumlah      int     `json:"jumlah" binding:"required"`
		Diskon      int     `json:"diskon"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	var inputs []service.UpdateHargaItemPOInput
	for _, it := range req {
		inputs = append(inputs, service.UpdateHargaItemPOInput{
			ID:          it.ID,
			HargaSatuan: it.HargaSatuan,
			Jumlah:      it.Jumlah,
			Diskon:      it.Diskon,
		})
	}
	if err := h.svc.UpdateHargaItemPO(inputs); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update harga item PO", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Harga item PO berhasil diperbarui!", nil)
}

func (h *PurchaseOrderHandler) UpdateItemsPO(c *gin.Context) {
	var req struct {
		NomorFaktur string `json:"nomor_faktur"`
		NomorPO     string `json:"nomor_po"`
		Catatan     string `json:"catatan"`
		Items       []struct {
			ProdukID    string  `json:"produk_id" binding:"required"`
			Jumlah      int     `json:"jumlah" binding:"required,gt=0"`
			HargaSatuan float64 `json:"harga_satuan" binding:"required"`
			Diskon      *int    `json:"diskon"`
		} `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	var items []service.CreatePOItemInput
	for _, it := range req.Items {
		items = append(items, service.CreatePOItemInput{
			ProdukID:    it.ProdukID,
			Jumlah:      it.Jumlah,
			HargaSatuan: it.HargaSatuan,
			Diskon:      it.Diskon,
		})
	}
	po, err := h.svc.UpdateItemsPO(c.Param("id"), service.CreatePOInput{
		NomorFaktur: req.NomorFaktur,
		NomorPO:     req.NomorPO,
		Catatan:     req.Catatan,
		Items:       items,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update item PO", err.Error())
		return
	}
	enc, _ := utils.EncryptAESJSON(po)
	response.Success(c, http.StatusOK, "Item PO berhasil diupdate!", enc)
}
