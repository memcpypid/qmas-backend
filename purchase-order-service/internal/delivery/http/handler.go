package httpdelivery

import (
	"context"
	"net/http"
	"strconv"

	"purchase-order-service/internal/entity"
	"purchase-order-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct{ svc *service.Service }

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }
func userID(c *gin.Context) string      { return c.GetHeader("X-User-ID") }
func userRole(c *gin.Context) string    { return c.GetHeader("X-User-Role") }
func fail(c *gin.Context, status int, err error) {
	c.JSON(status, gin.H{"success": false, "message": err.Error()})
}
func ok(c *gin.Context, status int, data any) { c.JSON(status, gin.H{"success": true, "data": data}) }

func (h *Handler) Create(c *gin.Context) {
	var req struct {
		NomorPO           string              `json:"nomor_po" binding:"required"`
		NomorFaktur       string              `json:"nomor_faktur" binding:"required"`
		GudangPemasokID   string              `json:"gudang_pemasok_id" binding:"required,uuid"`
		Catatan           string              `json:"catatan"`
		TanggalJatuhTempo string              `json:"tanggal_jatuh_tempo"`
		Items             []service.ItemInput `json:"items" binding:"required,min=1,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	po, err := h.svc.Create(c, userID(c), userRole(c), service.CreateInput{NomorPO: req.NomorPO, NomorFaktur: req.NomorFaktur, GudangPemasokID: req.GudangPemasokID, Catatan: req.Catatan, TanggalJatuhTempo: req.TanggalJatuhTempo, Items: req.Items})
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	ok(c, http.StatusCreated, po)
}
func (h *Handler) Get(c *gin.Context) {
	po, err := h.svc.ByID(c, c.Param("id"), userID(c))
	if err != nil {
		fail(c, http.StatusNotFound, err)
		return
	}
	ok(c, http.StatusOK, po)
}
func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.List(c, userID(c), userRole(c), limit, offset)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list, "meta": gin.H{"total": total, "limit": limit, "offset": offset}})
}
func (h *Handler) Ajukan(c *gin.Context)  { h.run(c, h.svc.Ajukan) }
func (h *Handler) Setujui(c *gin.Context) { h.run(c, h.svc.Setujui) }
func (h *Handler) Siapkan(c *gin.Context) { h.run(c, h.svc.Siapkan) }
func (h *Handler) Proses(c *gin.Context) {
	var req struct {
		MOU               string                     `json:"mou"`
		TanggalJatuhTempo string                     `json:"tanggal_jatuh_tempo"`
		Catatan           string                     `json:"catatan"`
		Keterangan        string                     `json:"keterangan"`
		Items             []service.ProcessItemInput `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && err.Error() != "EOF" {
		fail(c, http.StatusBadRequest, err)
		return
	}
	po, err := h.svc.Proses(c, c.Param("id"), userID(c), service.ProcessInput{MOU: req.MOU, TanggalJatuhTempo: req.TanggalJatuhTempo, Catatan: req.Catatan, Keterangan: req.Keterangan, Items: req.Items})
	if err != nil {
		fail(c, http.StatusConflict, err)
		return
	}
	ok(c, http.StatusOK, po)
}
func (h *Handler) Update(c *gin.Context) {
	var req struct {
		NomorPO     string              `json:"nomor_po" binding:"required"`
		NomorFaktur string              `json:"nomor_faktur"`
		Catatan     string              `json:"catatan"`
		Items       []service.ItemInput `json:"items" binding:"required,min=1,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	po, err := h.svc.Update(c, c.Param("id"), userID(c), service.CreateInput{NomorPO: req.NomorPO, NomorFaktur: req.NomorFaktur, Catatan: req.Catatan, Items: req.Items})
	if err != nil {
		fail(c, http.StatusConflict, err)
		return
	}
	ok(c, http.StatusOK, po)
}
func (h *Handler) UpdateHarga(c *gin.Context) {
	var req []struct {
		ID          string  `json:"id" binding:"required,uuid"`
		HargaSatuan float64 `json:"harga_satuan" binding:"gte=0"`
		Diskon      int     `json:"diskon" binding:"gte=0,lte=100"`
		Jumlah      int     `json:"jumlah" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	items := make([]entity.PurchaseOrderItem, 0, len(req))
	for _, it := range req {
		items = append(items, entity.PurchaseOrderItem{ID: uuid.MustParse(it.ID), HargaSatuan: it.HargaSatuan, Diskon: it.Diskon, Jumlah: it.Jumlah})
	}
	po, err := h.svc.UpdateHarga(c, c.Param("id"), userID(c), items)
	if err != nil {
		fail(c, http.StatusConflict, err)
		return
	}
	ok(c, http.StatusOK, po)
}
func (h *Handler) Kirim(c *gin.Context)  { h.run(c, h.svc.Kirim) }
func (h *Handler) Terima(c *gin.Context) { h.run(c, h.svc.Terima) }
func (h *Handler) Tolak(c *gin.Context) {
	var req struct {
		Catatan string `json:"catatan"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Catatan = "PO ditolak"
	}
	po, err := h.svc.Tolak(c, c.Param("id"), userID(c), req.Catatan)
	if err != nil {
		fail(c, http.StatusConflict, err)
		return
	}
	ok(c, http.StatusOK, po)
}
func (h *Handler) run(c *gin.Context, fn func(context.Context, string, string) (*entity.PurchaseOrder, error)) {
	po, err := fn(c, c.Param("id"), userID(c))
	if err != nil {
		fail(c, http.StatusConflict, err)
		return
	}
	ok(c, http.StatusOK, po)
}

// --- SuratJalan Handlers ---

func (h *Handler) SuratJalanList(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.SuratJalanGetAll(limit, offset)
	if err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list, "meta": gin.H{"total": total, "limit": limit, "offset": offset}})
}

func (h *Handler) SuratJalanByUser(c *gin.Context) {
	list, err := h.svc.SuratJalanByUser(userID(c))
	if err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	ok(c, http.StatusOK, list)
}

func (h *Handler) SuratJalanByPO(c *gin.Context) {
	list, err := h.svc.SuratJalanByPOID(c.Param("po_id"))
	if err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	ok(c, http.StatusOK, list)
}

func (h *Handler) SuratJalanGet(c *gin.Context) {
	sj, err := h.svc.SuratJalanByID(c.Param("id"))
	if err != nil {
		fail(c, http.StatusNotFound, err)
		return
	}
	ok(c, http.StatusOK, sj)
}

func (h *Handler) SuratJalanCreate(c *gin.Context) {
	var req service.SuratJalanInput
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	sj, err := h.svc.SuratJalanCreate(userID(c), req)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	ok(c, http.StatusCreated, sj)
}

func (h *Handler) SuratJalanUpdate(c *gin.Context) {
	var req service.SuratJalanInput
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	sj, err := h.svc.SuratJalanUpdate(c.Param("id"), userID(c), req)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	ok(c, http.StatusOK, sj)
}

func (h *Handler) SuratJalanDelete(c *gin.Context) {
	if err := h.svc.SuratJalanDelete(c.Param("id")); err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	ok(c, http.StatusOK, nil)
}
