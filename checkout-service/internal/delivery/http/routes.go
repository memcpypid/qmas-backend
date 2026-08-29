package httpdelivery

import (
	"checkout-service/internal/entity"
	"checkout-service/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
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
	var items []entity.CheckoutItemInput
	if err := c.ShouldBindJSON(&items); err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	out, err := h.svc.Create(c, user(c), items)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	ok(c, http.StatusOK, "Checkout berhasil disimpan!", gin.H{"items": out})
}
func (h *Handler) Get(c *gin.Context) {
	out, err := h.svc.Get(c, user(c))
	if err != nil {
		fail(c, http.StatusNotFound, err)
		return
	}
	ok(c, http.StatusOK, "Checkout ditemukan!", out)
}
func (h *Handler) Clear(c *gin.Context) {
	if err := h.svc.Clear(c, user(c)); err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	ok(c, http.StatusOK, "Checkout dihapus!", nil)
}
func Routes(r *gin.Engine, h *Handler) {
	api := r.Group("/api/checkout")
	api.Use(func(c *gin.Context) {
		if user(c) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "identity gateway tidak tersedia"})
			return
		}
		c.Next()
	})
	api.POST("", h.Create)
	api.GET("", h.Get)
	api.DELETE("", h.Clear)
}
