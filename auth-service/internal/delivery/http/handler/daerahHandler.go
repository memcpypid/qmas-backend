package handler

import (
	"auth-service/internal/entity"
	"auth-service/internal/service"
	"auth-service/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type DaerahHandler struct {
	repo   service.AuthRepository
	logger *zap.Logger
}

func NewDaerahHandler(repo service.AuthRepository, logger *zap.Logger) *DaerahHandler {
	return &DaerahHandler{repo: repo, logger: logger}
}

func (h *DaerahHandler) GetAllDaerah(c *gin.Context) {
	list, err := h.repo.GetAllDaerah()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *DaerahHandler) GetDaerahByID(c *gin.Context) {
	d, err := h.repo.GetDaerahByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Tidak ditemukan", err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

func (h *DaerahHandler) GetDaerahByWilayah(c *gin.Context) {
	list, err := h.repo.GetDaerahByWilayahID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *DaerahHandler) CreateDaerah(c *gin.Context) {
	var input struct {
		NamaDaerah  string `json:"nama_daerah"`
		KodeDaerah  string `json:"kode_daerah"`
		KodeWilayah string `json:"kode_wilayah"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	wilayah, err := h.repo.FindWilayahByKode(input.KodeWilayah)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wilayah tidak ditemukan"})
		return
	}
	d := &entity.Daerah{NamaDaerah: input.NamaDaerah, KodeDaerah: input.KodeDaerah, WilayahID: wilayah.ID}
	if err := h.repo.CreateDaerah(d); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

func (h *DaerahHandler) UpdateDaerah(c *gin.Context) {
	d, err := h.repo.GetDaerahByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tidak ditemukan"})
		return
	}
	if err := c.ShouldBindJSON(d); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.repo.UpdateDaerah(d)
	c.JSON(http.StatusOK, gin.H{"data": d})
}

func (h *DaerahHandler) DeleteDaerah(c *gin.Context) {
	if err := h.repo.DeleteDaerah(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

type WilayahHandler struct {
	repo   service.AuthRepository
	logger *zap.Logger
}

func NewWilayahHandler(repo service.AuthRepository, logger *zap.Logger) *WilayahHandler {
	return &WilayahHandler{repo: repo, logger: logger}
}

func (h *WilayahHandler) GetAllWilayah(c *gin.Context) {
	list, err := h.repo.GetAllWilayah()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *WilayahHandler) GetWilayahByID(c *gin.Context) {
	w, err := h.repo.GetWilayahByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": w})
}

func (h *WilayahHandler) CreateWilayah(c *gin.Context) {
	var w entity.Wilayah
	if err := c.ShouldBindJSON(&w); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.repo.CreateWilayah(&w)
	c.JSON(http.StatusOK, gin.H{"data": w})
}

func (h *WilayahHandler) UpdateWilayah(c *gin.Context) {
	w, err := h.repo.GetWilayahByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tidak ditemukan"})
		return
	}
	c.ShouldBindJSON(w)
	h.repo.UpdateWilayah(w)
	c.JSON(http.StatusOK, gin.H{"data": w})
}

func (h *WilayahHandler) DeleteWilayah(c *gin.Context) {
	h.repo.DeleteWilayah(c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
