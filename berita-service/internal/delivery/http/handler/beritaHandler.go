package handler

import (
	authproto "berita-service/auth-service/proto"
	"berita-service/internal/config"
	"berita-service/internal/service"
	"berita-service/pkg/response"
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type BeritaHandler struct {
	svc    service.BeritaService
	logger *zap.Logger
}

func NewBeritaHandler(svc service.BeritaService, logger *zap.Logger) *BeritaHandler {
	return &BeritaHandler{svc: svc, logger: logger}
}

type beritaResponse struct {
	ID            interface{}          `json:"id"`
	Judul         string               `json:"judul"`
	Slug          string               `json:"slug"`
	Deskripsi1    string               `json:"deskripsi1"`
	Deskripsi2    string               `json:"deskripsi2,omitempty"`
	Deskripsi3    string               `json:"deskripsi3,omitempty"`
	KontenLengkap string               `json:"konten_lengkap,omitempty"`
	Publish       bool                 `json:"publish"`
	Status        string               `json:"status"`
	TanggalTerbit time.Time            `json:"tanggal_terbit"`
	Kategori      string               `json:"kategori"`
	WilayahID     string               `json:"wilayah_id"`
	DaerahID      string               `json:"daerah_id"`
	Penulis       string               `json:"penulis"`
	Media         interface{}          `json:"media,omitempty"`
	ViewCount     int64                `json:"view_count"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
}

func (h *BeritaHandler) GetAllBerita(c *gin.Context) {
	list, err := h.svc.GetAll(service.BeritaFilter{})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}

	idMap := make(map[string]bool)
	for _, b := range list {
		idMap[b.PenulisID] = true
	}
	var userIDs []string
	for id := range idMap {
		userIDs = append(userIDs, id)
	}

	userDataResp, err := config.AuthGRPCClient.UserDataList(context.Background(), &authproto.UserDataRequestList{UserID: userIDs})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal ambil data user", err.Error())
		return
	}

	var hasil []beritaResponse
	for _, b := range list {
		u := userDataResp.Users[b.PenulisID]
		var penulis string
		if u != nil {
			penulis = u.NamaDepan + " " + u.NamaBelakang
		}
		hasil = append(hasil, beritaResponse{
			ID: b.ID, Judul: b.Judul, Slug: b.Slug, Deskripsi1: b.Deskripsi1,
			Deskripsi2: b.Deskripsi2, Deskripsi3: b.Deskripsi3, KontenLengkap: b.KontenLengkap,
			Publish: b.Publish, Status: b.Status, TanggalTerbit: b.TanggalTerbit,
			Kategori: b.Kategori, WilayahID: b.WilayahID, DaerahID: b.DaerahID,
			Penulis: penulis, Media: b.Media, ViewCount: b.ViewCount,
			CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
		})
	}
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", hasil)
}

func (h *BeritaHandler) GetAllBeritaQuery(c *gin.Context) {
	list, err := h.svc.GetAll(service.BeritaFilter{
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
		Status:    c.Query("status"),
		Publish:   c.Query("publish"),
		Kategori:  c.Query("kategori"),
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", list)
}

func (h *BeritaHandler) GetBeritaByID(c *gin.Context) {
	b, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Data tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", b)
}

func (h *BeritaHandler) GetDetailBeritaBySlug(c *gin.Context) {
	b, related, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Data tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", gin.H{
		"berita": b, "berita_terkait": related,
	})
}

func (h *BeritaHandler) CreateBerita(c *gin.Context) {
	userIDRaw, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	userIDStr, ok := userIDRaw.(string)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Format user ID tidak valid!", "Token korup")
		return
	}

	tanggalTerbit, err := time.Parse("2006-01-02", c.PostForm("tanggal_terbit"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Format tanggal tidak valid", err.Error())
		return
	}

	var mediaURLs []string
	form, _ := c.MultipartForm()
	if form != nil {
		for _, file := range form.File["files[]"] {
			filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
			savePath := filepath.Join("uploads/berita", filename)
			c.SaveUploadedFile(file, savePath)
			mediaURLs = append(mediaURLs, "/uploads/berita/"+filename)
		}
	}

	b, err := h.svc.Create(service.CreateBeritaInput{
		Judul:         c.PostForm("judul"),
		Slug:          c.PostForm("slug"),
		Deskripsi1:    c.PostForm("deskripsi1"),
		Deskripsi2:    c.PostForm("deskripsi2"),
		Deskripsi3:    c.PostForm("deskripsi3"),
		KontenLengkap: c.PostForm("konten_lengkap"),
		Publish:       c.PostForm("publish") == "true",
		Status:        c.PostForm("status"),
		TanggalTerbit: tanggalTerbit,
		Kategori:      c.PostForm("kategori"),
		WilayahID:     c.PostForm("wilayah_id"),
		DaerahID:      c.PostForm("daerah_id"),
		PenulisID:     userIDStr,
		MediaURLs:     mediaURLs,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan berita", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berita berhasil ditambahkan", b)
}

func (h *BeritaHandler) UpdateBerita(c *gin.Context) {
	id := c.Param("id")
	tanggalTerbit, err := time.Parse("2006-01-02", c.PostForm("tanggal_terbit"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Format tanggal tidak valid", err.Error())
		return
	}

	var mediaURLs []string
	form, _ := c.MultipartForm()
	if form != nil {
		for _, file := range form.File["files[]"] {
			filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
			savePath := filepath.Join("uploads/berita", filename)
			c.SaveUploadedFile(file, savePath)
			mediaURLs = append(mediaURLs, "/uploads/berita/"+filename)
		}
	}

	if err = h.svc.Update(id, service.UpdateBeritaInput{
		Judul:         c.PostForm("judul"),
		Slug:          c.PostForm("slug"),
		Deskripsi1:    c.PostForm("deskripsi1"),
		Deskripsi2:    c.PostForm("deskripsi2"),
		Deskripsi3:    c.PostForm("deskripsi3"),
		KontenLengkap: c.PostForm("konten_lengkap"),
		Publish:       c.PostForm("publish") == "true",
		Status:        c.PostForm("status"),
		TanggalTerbit: tanggalTerbit,
		Kategori:      c.PostForm("kategori"),
		WilayahID:     c.PostForm("wilayah_id"),
		DaerahID:      c.PostForm("daerah_id"),
		MediaURLs:     mediaURLs,
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengupdate berita!", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berita berhasil diupdate", gin.H{"id": id})
}

func (h *BeritaHandler) DeleteBerita(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus data", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Dihapus!", nil)
}

func (h *BeritaHandler) DeleteMediaBerita(c *gin.Context) {
	err := h.svc.DeleteMedia(c.Param("berita_id"), c.Param("media_id"))
	if err != nil {
		if err.Error() == "media tidak ditemukan" {
			response.Error(c, http.StatusNotFound, "Media tidak ditemukan atau sudah dihapus", "")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus media", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Media berhasil dihapus", nil)
}

