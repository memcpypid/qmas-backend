package handler

import (
	"auth-service/internal/dto"
	"auth-service/internal/service"
	"auth-service/pkg/response"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type EcommerceHandler struct {
	svc    service.EcommerceService
	logger *zap.Logger
}

func NewEcommerceHandler(svc service.EcommerceService, logger *zap.Logger) *EcommerceHandler {
	return &EcommerceHandler{svc: svc, logger: logger}
}

func (h *EcommerceHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	accessToken, refreshToken, err := h.svc.Login(req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "Login gagal", err.Error())
		return
	}

	maxAge := 60 * 60 * 24 // 1 hari
	c.SetCookie(os.Getenv("COOKIE_NAME_ACCESS"), accessToken, maxAge, "/", "", false, true)
	c.SetCookie(os.Getenv("COOKIE_NAME_REFRESH"), refreshToken, 60*60*24*30, "/", "", false, true)
	response.Success(c, http.StatusOK, "Login berhasil!", gin.H{"access_token": accessToken})
}

func (h *EcommerceHandler) Logout(c *gin.Context) {
	userID, _ := c.Get("userID")
	sessionID := c.GetHeader("X-Session-ID")
	if err := h.svc.Logout(userID.(string), sessionID); err != nil {
		response.Error(c, http.StatusInternalServerError, "Logout gagal", err.Error())
		return
	}
	c.SetCookie(os.Getenv("COOKIE_NAME_ACCESS"), "", -1, "/", "", false, true)
	c.SetCookie(os.Getenv("COOKIE_NAME_REFRESH"), "", -1, "/", "", false, true)
	response.Success(c, http.StatusOK, "Logout berhasil!", nil)
}

func (h *EcommerceHandler) RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie(os.Getenv("COOKIE_NAME_REFRESH"))
	if err != nil || refreshToken == "" {
		response.Error(c, http.StatusUnauthorized, "Refresh token tidak ditemukan", "")
		return
	}
	newAccess, newRefresh, err := h.svc.RefreshToken(refreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "Refresh token tidak valid", err.Error())
		return
	}
	c.SetCookie(os.Getenv("COOKIE_NAME_ACCESS"), newAccess, 60*60*24, "/", "", false, true)
	c.SetCookie(os.Getenv("COOKIE_NAME_REFRESH"), newRefresh, 60*60*24*30, "/", "", false, true)
	response.Success(c, http.StatusOK, "Token diperbarui!", gin.H{"access_token": newAccess})
}

func (h *EcommerceHandler) Register(c *gin.Context) {
	var req struct {
		Email             string `json:"email" binding:"required,email"`
		Password          string `json:"password" binding:"required,min=6"`
		Role              string `json:"role" binding:"required"`
		Verified          bool   `json:"verified"`
		NamaDepan         string `json:"nama_depan" binding:"required"`
		NamaBelakang      string `json:"nama_belakang"`
		NoWA              string `json:"no_wa"`
		Alamat            string `json:"alamat"`
		DaerahID          string `json:"daerah_id" binding:"required"`
		WilayahID         string `json:"wilayah_id" binding:"required"`
		KategoriHargaID   string `json:"kategori_harga_id"`
		GudangID          string `json:"gudang_id"`
		NamaAgen          string `json:"nama_agen"`
		AlamatAgen        string `json:"alamat_agen"`
		NamaDistributor   string `json:"nama_distributor"`
		AlamatDistributor string `json:"alamat_distributor"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	user, err := h.svc.Register(service.RegisterEcommerceInput{
		Email: req.Email, Password: req.Password, Role: req.Role, Verified: req.Verified,
		NamaDepan: req.NamaDepan, NamaBelakang: req.NamaBelakang, NoWA: req.NoWA, Alamat: req.Alamat,
		DaerahID: req.DaerahID, WilayahID: req.WilayahID, KategoriHargaID: req.KategoriHargaID,
		GudangID: req.GudangID, NamaAgen: req.NamaAgen, AlamatAgen: req.AlamatAgen,
		NamaDistributor: req.NamaDistributor, AlamatDistributor: req.AlamatDistributor,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Registrasi gagal", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Registrasi berhasil!", dto.FromUserEcommerce(user))
}

func (h *EcommerceHandler) GetAllUserEcommerce(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.GetAll(limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", dto.FromUserEcommerceList(list), limit, offset, int(total))
}

func (h *EcommerceHandler) GetUserEcommerceByID(c *gin.Context) {
	user, err := h.svc.GetByID(c.Param("user_id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "User tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromUserEcommerce(user))
}

func (h *EcommerceHandler) UpdateUserEcommerce(c *gin.Context) {
	var req struct {
		Email             string `json:"email"`
		Password          string `json:"password"`
		Role              string `json:"role"`
		Verified          bool   `json:"verified"`
		NamaDepan         string `json:"nama_depan"`
		NamaBelakang      string `json:"nama_belakang"`
		NoWA              string `json:"no_wa"`
		Alamat            string `json:"alamat"`
		DaerahID          string `json:"daerah_id"`
		WilayahID         string `json:"wilayah_id"`
		KategoriHargaID   string `json:"kategori_harga_id"`
		GudangID          string `json:"gudang_id"`
		NamaDistributor   string `json:"nama_distributor"`
		AlamatDistributor string `json:"alamat_distributor"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	user, err := h.svc.Update(c.Param("user_id"), service.RegisterEcommerceInput{
		Email: req.Email, Password: req.Password, Role: req.Role, Verified: req.Verified,
		NamaDepan: req.NamaDepan, NamaBelakang: req.NamaBelakang, NoWA: req.NoWA, Alamat: req.Alamat,
		DaerahID: req.DaerahID, WilayahID: req.WilayahID, KategoriHargaID: req.KategoriHargaID,
		GudangID: req.GudangID, NamaDistributor: req.NamaDistributor, AlamatDistributor: req.AlamatDistributor,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromUserEcommerce(user))
}

func (h *EcommerceHandler) DeleteUserEcommerce(c *gin.Context) {
	if err := h.svc.Delete(c.Param("user_id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "User berhasil dihapus!", nil)
}

// GetCurrentUserEcommerce returns the logged-in ecommerce user's data
func (h *EcommerceHandler) GetCurrentUserEcommerce(c *gin.Context) {
	userID, _ := c.Get("userID")
	user, err := h.svc.GetByID(userID.(string))
	if err != nil {
		response.Error(c, http.StatusNotFound, "User tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromUserEcommerce(user))
}

func (h *EcommerceHandler) VerifikasiAkunEcommerce(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Token wajib diisi", err.Error())
		return
	}
	if err := h.svc.VerifikasiAkun(req.Token); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Akun berhasil diverifikasi!", nil)
}

func (h *EcommerceHandler) GetUserAuthEcommerce(c *gin.Context) {
	userID, _ := c.Get("userID")
	user, err := h.svc.GetUserAuth(userID.(string))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromUserEcommerce(user))
}

// InternalGetEcommerceUserByDataUserIDs - called by other services via HTTP REST
func (h *EcommerceHandler) InternalGetEcommerceUserByDataUserIDs(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	list, err := h.svc.GetByDataUserIDs(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data user"})
		return
	}
	result := make(map[string]gin.H, len(list))
	for _, u := range list {
		result[u.DataUser.ID.String()] = gin.H{
			"nama_depan":    u.DataUser.NamaDepan,
			"nama_belakang": u.DataUser.NamaBelakang,
			"no_wa":         u.DataUser.NoWA,
			"email":         u.Email,
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *EcommerceHandler) DeleteBatchUserEcommerce(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format tidak valid", err.Error())
		return
	}
	if err := h.svc.DeleteBatch(req.IDs); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "User berhasil dihapus!", nil)
}
