package handler

import (
	authproto "berita-service/auth-service/proto"
	"berita-service/internal/config"
	"berita-service/internal/dto"
	"berita-service/internal/service"
	"berita-service/internal/storage"
	"berita-service/pkg/response"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type BeritaHandler struct {
	svc     service.BeritaService
	logger  *zap.Logger
	storage *storage.Client
}

func NewBeritaHandler(svc service.BeritaService, logger *zap.Logger, media *storage.Client) *BeritaHandler {
	return &BeritaHandler{svc: svc, logger: logger, storage: media}
}

func (h *BeritaHandler) rollbackUploads(c *gin.Context, urls []string) {
	for _, url := range urls {
		_ = h.storage.DeleteURL(c.Request.Context(), url)
	}
}

func (h *BeritaHandler) GetAllBerita(c *gin.Context) {
	list, err := h.svc.GetAll(service.BeritaFilter{})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}

	idMap := make(map[string]bool)
	for _, b := range list {
		if b.PenulisID == "" {
			continue
		}
		idMap[b.PenulisID] = true
	}
	var userIDs []string
	for id := range idMap {
		userIDs = append(userIDs, id)
	}

	type userInfo struct {
		NamaDepan    string `json:"nama_depan"`
		NamaBelakang string `json:"nama_belakang"`
	}
	userMap := map[string]*userInfo{}

	if len(userIDs) == 0 {
		// Tidak ada penulis untuk di-resolve — skip panggilan ke auth-service.
	} else if config.CommProtocol == "http" && config.HTTPAuthURL != "" {
		url := fmt.Sprintf("%s/internal/auth/admin-user-list", config.HTTPAuthURL)
		body, _ := json.Marshal(map[string][]string{"user_ids": userIDs})
		httpResp, err := (&http.Client{Timeout: 5 * time.Second}).Post(url, "application/json", bytes.NewReader(body))
		if err == nil {
			defer httpResp.Body.Close()
			if httpResp.StatusCode == http.StatusOK {
				var result struct {
					Data struct {
						Users map[string]*userInfo `json:"users"`
					} `json:"data"`
				}
				if err := json.NewDecoder(httpResp.Body).Decode(&result); err == nil {
					userMap = result.Data.Users
				}
			} else {
				b, _ := io.ReadAll(httpResp.Body)
				response.Error(c, http.StatusInternalServerError, "Gagal ambil data user", string(b))
				return
			}
		}
	} else if config.AuthGRPCClient != nil {
		userDataResp, err := config.AuthGRPCClient.UserDataList(context.Background(), &authproto.UserDataRequestList{UserID: userIDs})
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal ambil data user", err.Error())
			return
		}
		for id, u := range userDataResp.Users {
			userMap[id] = &userInfo{NamaDepan: u.NamaDepan, NamaBelakang: u.NamaBelakang}
		}
	}

	var hasil []dto.BeritaWithPenulisResponse
	for _, b := range list {
		u := userMap[b.PenulisID]
		var penulis string
		if u != nil {
			penulis = u.NamaDepan + " " + u.NamaBelakang
		}
		hasil = append(hasil, dto.FromBeritaWithPenulis(&b, penulis))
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
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", dto.FromBeritaList(list))
}

func (h *BeritaHandler) GetBeritaByID(c *gin.Context) {
	b, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Data tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", dto.FromBerita(b))
}

func (h *BeritaHandler) GetDetailBeritaBySlug(c *gin.Context) {
	b, related, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Data tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Diambil!", gin.H{
		"berita": dto.FromBerita(b), "berita_terkait": dto.FromBeritaList(*related),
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
		if len(form.File["files[]"]) > 10 {
			response.Error(c, http.StatusBadRequest, "Maksimal 10 media berita", "")
			return
		}
		for _, file := range form.File["files[]"] {
			url, err := h.storage.Upload(c.Request.Context(), "berita", file)
			if err != nil {
				h.rollbackUploads(c, mediaURLs)
				response.Error(c, http.StatusInternalServerError, "Gagal mengunggah media", err.Error())
				return
			}
			mediaURLs = append(mediaURLs, url)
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
		h.rollbackUploads(c, mediaURLs)
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan berita", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berita berhasil ditambahkan", dto.FromBerita(b))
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
		if len(form.File["files[]"]) > 10 {
			response.Error(c, http.StatusBadRequest, "Maksimal 10 media berita", "")
			return
		}
		for _, file := range form.File["files[]"] {
			url, err := h.storage.Upload(c.Request.Context(), "berita", file)
			if err != nil {
				h.rollbackUploads(c, mediaURLs)
				response.Error(c, http.StatusInternalServerError, "Gagal mengunggah media", err.Error())
				return
			}
			mediaURLs = append(mediaURLs, url)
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
		h.rollbackUploads(c, mediaURLs)
		response.Error(c, http.StatusInternalServerError, "Gagal mengupdate berita!", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berita berhasil diupdate", gin.H{"id": id})
}

func (h *BeritaHandler) DeleteBerita(c *gin.Context) {
	berita, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Berita tidak ditemukan", err.Error())
		return
	}
	if err := h.svc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus data", err.Error())
		return
	}
	for _, media := range berita.Media {
		_ = h.storage.DeleteURL(c.Request.Context(), media.ImageURL)
	}
	response.Success(c, http.StatusOK, "Data Artikel Berhasil Dihapus!", nil)
}

func (h *BeritaHandler) DeleteMediaBerita(c *gin.Context) {
	berita, err := h.svc.GetByID(c.Param("berita_id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Berita tidak ditemukan", err.Error())
		return
	}
	var mediaURL string
	for _, media := range berita.Media {
		if media.ID.Hex() == c.Param("media_id") {
			mediaURL = media.ImageURL
			break
		}
	}
	err = h.svc.DeleteMedia(c.Param("berita_id"), c.Param("media_id"))
	if err != nil {
		if err.Error() == "media tidak ditemukan" {
			response.Error(c, http.StatusNotFound, "Media tidak ditemukan atau sudah dihapus", "")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus media", err.Error())
		return
	}
	if mediaURL != "" {
		_ = h.storage.DeleteURL(c.Request.Context(), mediaURL)
	}
	response.Success(c, http.StatusOK, "Media berhasil dihapus", nil)
}
