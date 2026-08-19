package handler

import (
	"net/http"
	"statistik-service/internal/service"
	"statistik-service/internal/utils"
	"statistik-service/pkg/response"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type StatistikHandler struct {
	svc    service.StatistikService
	logger *zap.Logger
}

func NewStatistikHandler(svc service.StatistikService, logger *zap.Logger) *StatistikHandler {
	return &StatistikHandler{svc: svc, logger: logger}
}

func (h *StatistikHandler) GetHarian(c *gin.Context) {
	userID, _ := c.Get("userID")
	tanggal := c.DefaultQuery("tanggal", time.Now().Format("2006-01-02"))

	data, err := h.svc.GetHarian(userID.(string), tanggal)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "")
		return
	}
	enc, _ := utils.EncryptAESJSON(data)
	response.Success(c, http.StatusOK, "Statistik harian berhasil diambil", enc)
}

func (h *StatistikHandler) GetBulanan(c *gin.Context) {
	userID, _ := c.Get("userID")
	bulan := c.DefaultQuery("bulan", time.Now().Format("2006-01"))

	data, err := h.svc.GetBulanan(userID.(string), bulan)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "")
		return
	}
	enc, _ := utils.EncryptAESJSON(data)
	response.Success(c, http.StatusOK, "Statistik bulanan berhasil diambil", enc)
}

func (h *StatistikHandler) GetLowStockAlert(c *gin.Context) {
	userID, _ := c.Get("userID")
	minStok, _ := strconv.Atoi(c.DefaultQuery("min_stok", "10"))

	data, err := h.svc.GetLowStockAlert(userID.(string), minStok)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "")
		return
	}
	enc, _ := utils.EncryptAESJSON(data)
	response.Success(c, http.StatusOK, "Alert stok rendah berhasil diambil", enc)
}
