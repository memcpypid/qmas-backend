package handler

import (
	"errors"
	"gudang-service/internal/service"
	"gudang-service/internal/utils"
	"gudang-service/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type GudangHandler struct {
	svc    service.GudangService
	logger *zap.Logger
}

func NewGudangHandler(svc service.GudangService, logger *zap.Logger) *GudangHandler {
	return &GudangHandler{svc: svc, logger: logger}
}

func (h *GudangHandler) GetAllGudang(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.GetAll(limit, offset, c.Query("start_date"), c.Query("end_date"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.SuccessPagination(c, http.StatusOK, "Berhasil ambil data Gudang!", encrypted, limit, offset, int(total))
}

func (h *GudangHandler) GetGudangByID(c *gin.Context) {
	g, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Gudang tidak ditemukan!", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(g)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *GudangHandler) GetGudangByUserID(c *gin.Context) {
	userID, _ := c.Get("userID")
	g, err := h.svc.GetByUserID(userID.(string))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Gudang tidak ditemukan!", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(g)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *GudangHandler) GetGudangMutasi(c *gin.Context) {
	userID, _ := c.Get("userID")
	list, err := h.svc.GetMutasiList(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *GudangHandler) GetAllGudangPabrik(c *gin.Context) {
	list, err := h.svc.GetAllGudangPabrik()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *GudangHandler) GetAllGudangMarketing(c *gin.Context) {
	list, err := h.svc.GetAllGudangMarketing()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *GudangHandler) GetPabrikReturn(c *gin.Context) {
	userID, _ := c.Get("userID")
	list, err := h.svc.GetPabrikReturn(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(list)
	response.Success(c, http.StatusOK, "Berhasil!", encrypted)
}

func (h *GudangHandler) CreateGudang(c *gin.Context) {
	var req struct {
		Nama      string   `json:"nama" binding:"required"`
		Alamat    string   `json:"alamat" binding:"required"`
		Tipe      string   `json:"tipe"`
		DaerahID  string   `json:"daerah_id" binding:"required,uuid"`
		WilayahID string   `json:"wilayah_id" binding:"required,uuid"`
		UserIDs   []string `json:"user_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}
	g, err := h.svc.Create(service.CreateGudangInput{
		Nama: req.Nama, Alamat: req.Alamat, Tipe: req.Tipe,
		DaerahID: req.DaerahID, WilayahID: req.WilayahID, UserIDs: req.UserIDs,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(g)
	response.Success(c, http.StatusCreated, "Gudang berhasil dibuat!", encrypted)
}

func (h *GudangHandler) UpdateGudang(c *gin.Context) {
	var req struct {
		Nama      string   `json:"nama"`
		Alamat    string   `json:"alamat"`
		Tipe      string   `json:"tipe"`
		DaerahID  string   `json:"daerah_id"`
		WilayahID string   `json:"wilayah_id"`
		Aktif     bool     `json:"aktif"`
		UserIDs   []string `json:"user_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Input tidak valid", err.Error())
		return
	}
	g, err := h.svc.Update(c.Param("id"), service.UpdateGudangInput{
		Nama: req.Nama, Alamat: req.Alamat, Tipe: req.Tipe, Aktif: req.Aktif,
		DaerahID: req.DaerahID, WilayahID: req.WilayahID, UserIDs: req.UserIDs,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update", err.Error())
		return
	}
	encrypted, _ := utils.EncryptAESJSON(g)
	response.Success(c, http.StatusOK, "Berhasil update!", encrypted)
}

func (h *GudangHandler) DeleteGudang(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil menghapus!", nil)
}

// InternalGetGudangByID - called by other services via HTTP REST
func (h *GudangHandler) InternalGetGudangByID(c *gin.Context) {
	g, err := h.svc.GetByID(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "Gudang tidak ditemukan", "")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil gudang", err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"id": g.ID.String(), "nama": g.Nama, "alamat": g.Alamat,
		"daerah_id": g.DaerahID.String(), "wilayah_id": g.WilayahID.String(), "aktif": g.Aktif,
	}})
}

// InternalGetGudangByUserID - called by other services via HTTP REST
func (h *GudangHandler) InternalGetGudangByUserID(c *gin.Context) {
	_ = uuid.New() // ensure uuid compiles
	g, err := h.svc.GetByUserID(c.Param("userId"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "Gudang tidak ditemukan", "")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil gudang", err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"id": g.ID.String(), "nama": g.Nama, "alamat": g.Alamat,
		"daerah_id": g.DaerahID.String(), "wilayah_id": g.WilayahID.String(), "aktif": g.Aktif,
	}})
}
