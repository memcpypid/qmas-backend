package handler

import (
	"errors"
	"gudang-service/internal/dto"
	"gudang-service/internal/service"
	"gudang-service/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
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
	response.SuccessPagination(c, http.StatusOK, "Berhasil ambil data Gudang!", dto.FromGudangList(list), limit, offset, int(total))
}

func (h *GudangHandler) GetGudangByID(c *gin.Context) {
	g, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Gudang tidak ditemukan!", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromGudang(g))
}

func (h *GudangHandler) GetGudangByUserID(c *gin.Context) {
	userID, _ := c.Get("userID")
	g, err := h.svc.GetByUserID(userID.(string))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Gudang tidak ditemukan!", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromGudang(g))
}

func (h *GudangHandler) GetGudangMutasi(c *gin.Context) {
	userID, _ := c.Get("userID")
	list, err := h.svc.GetMutasiList(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromGudangList(list))
}

func (h *GudangHandler) GetAllGudangPabrik(c *gin.Context) {
	list, err := h.svc.GetAllGudangPabrik()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromGudangList(list))
}

func (h *GudangHandler) GetAllGudangMarketing(c *gin.Context) {
	list, err := h.svc.GetAllGudangMarketing()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromGudangList(list))
}

func (h *GudangHandler) GetPabrikReturn(c *gin.Context) {
	userID, _ := c.Get("userID")
	list, err := h.svc.GetPabrikReturn(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromGudangList(list))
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
	response.Success(c, http.StatusCreated, "Gudang berhasil dibuat!", dto.FromGudang(g))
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
	response.Success(c, http.StatusOK, "Berhasil update!", dto.FromGudang(g))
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
		"daerah_id": g.DaerahID.String(), "wilayah_id": g.WilayahID.String(), "tipe": g.Tipe, "aktif": g.Aktif,
	}})
}

// InternalGetAllGudang - returns all gudang list for inter-service HTTP calls
func (h *GudangHandler) InternalGetAllGudang(c *gin.Context) {
	list, _, err := h.svc.GetAll(1000, 0, "", "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	gudangs := make([]gin.H, 0, len(list))
	for _, g := range list {
		gudangs = append(gudangs, gin.H{
			"id": g.ID.String(), "nama": g.Nama, "alamat": g.Alamat,
			"daerah_id": g.DaerahID.String(), "wilayah_id": g.WilayahID.String(), "tipe": g.Tipe, "aktif": g.Aktif,
		})
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"gudangs": gudangs}})
}

// InternalGetGudangByUserID - called by other services via HTTP REST
func (h *GudangHandler) InternalGetGudangByUserID(c *gin.Context) {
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
		"daerah_id": g.DaerahID.String(), "wilayah_id": g.WilayahID.String(), "tipe": g.Tipe, "aktif": g.Aktif,
	}})
}

func (h *GudangHandler) InternalGetAllGudangByUserID(c *gin.Context) {
	list, err := h.svc.GetAllByUserID(c.Param("userId"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil gudang", err.Error())
		return
	}
	out := make([]gin.H, 0, len(list))
	for _, g := range list {
		out = append(out, gin.H{"id": g.ID.String(), "nama": g.Nama, "tipe": g.Tipe, "aktif": g.Aktif})
	}
	c.JSON(http.StatusOK, gin.H{"data": out})
}
