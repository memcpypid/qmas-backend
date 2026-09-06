package httpdelivery

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"mutasi-stok-service/internal/service"
)

type Handler struct{ svc *service.Service }

func New(s *service.Service) *Handler { return &Handler{svc: s} }
func user(c *gin.Context) string      { return c.GetHeader("X-User-ID") }
func ok(c *gin.Context, status int, message string, data any) {
	c.JSON(status, gin.H{"success": true, "message": message, "data": data})
}
func fail(c *gin.Context, status int, err error) {
	c.JSON(status, gin.H{"success": false, "message": err.Error(), "error": err.Error()})
}
func (h *Handler) Create(c *gin.Context) {
	var req struct {
		ProdukID          string  `json:"produk_id" binding:"omitempty,uuid"`
		GudangAsalID      string  `json:"gudang_asal_id" binding:"required,uuid"`
		GudangTujuanID    string  `json:"gudang_tujuan_id" binding:"required,uuid"`
		StokMasukHarianID string  `json:"stok_masuk_harian_id"`
		Jumlah            int     `json:"jumlah" binding:"omitempty,gt=0"`
		Tanggal           string  `json:"tanggal"`
		Keterangan        *string `json:"keterangan"`
		Catatan           string  `json:"catatan"`
		Items             []struct {
			ProdukID string `json:"produk_id" binding:"required,uuid"`
			Jumlah   int    `json:"jumlah" binding:"required,gt=0"`
			Catatan  string `json:"catatan"`
		} `json:"items" binding:"omitempty,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	ket := req.Catatan
	if req.Keterangan != nil {
		ket = *req.Keterangan
	}
	inputs := make([]service.CreateInput, 0, len(req.Items))
	if len(req.Items) > 0 {
		for _, item := range req.Items {
			itemKet := item.Catatan
			if itemKet == "" {
				itemKet = ket
			}
			inputs = append(inputs, service.CreateInput{ProdukID: item.ProdukID, GudangAsalID: req.GudangAsalID, GudangTujuanID: req.GudangTujuanID, Jumlah: item.Jumlah, Tanggal: req.Tanggal, Keterangan: itemKet})
		}
	} else {
		if req.ProdukID == "" || req.Jumlah <= 0 {
			fail(c, http.StatusBadRequest, fmt.Errorf("produk_id dan jumlah wajib diisi"))
			return
		}
		inputs = append(inputs, service.CreateInput{ProdukID: req.ProdukID, GudangAsalID: req.GudangAsalID, GudangTujuanID: req.GudangTujuanID, Jumlah: req.Jumlah, Tanggal: req.Tanggal, Keterangan: ket})
	}
	m, err := h.svc.CreateBatch(c, user(c), inputs)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	ok(c, http.StatusCreated, "Mutasi stok berhasil dibuat", m)
}
func (h *Handler) run(c *gin.Context, message string, fn func(*gin.Context, string, string) (any, error)) {
	data, err := fn(c, c.Param("id"), user(c))
	if err != nil {
		fail(c, http.StatusConflict, err)
		return
	}
	ok(c, http.StatusOK, message, data)
}
func (h *Handler) Proses(c *gin.Context) {
	h.run(c, "Mutasi berhasil diproses", func(ctx *gin.Context, id, u string) (any, error) { return h.svc.Proses(ctx, id, u) })
}
func (h *Handler) Kirim(c *gin.Context) {
	h.run(c, "Mutasi berhasil dikirim", func(ctx *gin.Context, id, u string) (any, error) { return h.svc.Kirim(ctx, id, u) })
}
func (h *Handler) Tolak(c *gin.Context) {
	h.run(c, "Mutasi berhasil ditolak", func(ctx *gin.Context, id, u string) (any, error) { return h.svc.Tolak(ctx, id, u) })
}
func (h *Handler) Terima(c *gin.Context) {
	h.run(c, "Mutasi berhasil diverifikasi", func(ctx *gin.Context, id, u string) (any, error) { return h.svc.Terima(ctx, id, u) })
}
func (h *Handler) list(c *gin.Context, incoming bool) {
	date := c.Query("tanggal")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	data, err := h.svc.List(c, user(c), date, incoming)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	ok(c, http.StatusOK, "Berhasil mengambil data mutasi", data)
}
func (h *Handler) Masuk(c *gin.Context)  { h.list(c, true) }
func (h *Handler) Keluar(c *gin.Context) { h.list(c, false) }

func Routes(r *gin.Engine, h *Handler) {
	internal := r.Group("/internal")
	internal.GET("/mutasi/range", InternalGetMutasiRange)

	api := r.Group("/api/stok/mutasi-stok")
	api.Use(func(c *gin.Context) {
		if user(c) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "identity gateway tidak tersedia"})
			return
		}
		c.Next()
	})
	api.POST("", h.Create)
	api.GET("/masuk", h.Masuk)
	api.GET("/keluar", h.Keluar)
	api.PATCH("/:id/proses", h.Proses)
	api.PATCH("/:id/kirim", h.Kirim)
	api.PUT("/terima/:id", h.Terima)
	api.PUT("/tolak/:id", h.Tolak)
}
