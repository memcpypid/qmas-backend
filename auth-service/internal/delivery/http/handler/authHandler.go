package handler

import (
	"auth-service/internal/dto"
	"auth-service/internal/entity"
	"auth-service/internal/service"
	"auth-service/internal/utils"
	"auth-service/pkg/response"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AuthHandler struct {
	svc    service.AuthService
	db     *gorm.DB
	logger *zap.Logger
}

func NewAuthHandler(svc service.AuthService, db *gorm.DB, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{svc: svc, db: db, logger: logger}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Form tidak valid", err.Error())
		return
	}
	accessToken, rawRefresh, err := h.svc.Login(input.Email, input.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error(), "")
		return
	}
	setAccessTokenCookie(c, accessToken)
	setRefreshTokenCookie(c, rawRefresh)
	response.Success(c, http.StatusOK, "Login berhasil!", "authenticated")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	userID, _ := c.Get("userID")
	sessionID, _ := c.Get("sessionID")
	if err := h.svc.Logout(userID.(string), sessionID.(string)); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal logout", err.Error())
		return
	}
	c.SetCookie(os.Getenv("COOKIE_NAME_ACCESS"), "", -1, "/", "", false, true)
	c.SetCookie(os.Getenv("COOKIE_NAME_REFRESH"), "", -1, "/", "", false, true)
	response.Success(c, http.StatusOK, "Logout berhasil!", nil)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie(os.Getenv("COOKIE_NAME_REFRESH"))
	if err != nil || refreshToken == "" {
		response.Error(c, http.StatusUnauthorized, "Refresh token tidak ditemukan", "")
		return
	}
	accessToken, newRaw, err := h.svc.RefreshToken(refreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error(), "")
		return
	}
	setAccessTokenCookie(c, accessToken)
	setRefreshTokenCookie(c, newRaw)
	response.Success(c, http.StatusOK, "Token diperbarui!", nil)
}

func (h *AuthHandler) RegisterAdmin(c *gin.Context) {
	isAdmin, _ := c.Get("IsAdmin")
	isAdminBool, _ := isAdmin.(bool)
	var input struct {
		Email        string `json:"email"`
		Password     string `json:"password"`
		Role         string `json:"role"`
		Verified     bool   `json:"verified"`
		NamaDepan    string `json:"nama_depan"`
		NamaBelakang string `json:"nama_belakang"`
		NoWA         string `json:"no_wa"`
		Alamat       string `json:"alamat"`
		DaerahID     string `json:"daerah_id"`
		WilayahID    string `json:"wilayah_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Form kurang lengkap", err.Error())
		return
	}
	user, err := h.svc.Register(service.RegisterInput{
		Email: input.Email, Password: input.Password, Role: input.Role,
		Verified: input.Verified, NamaDepan: input.NamaDepan, NamaBelakang: input.NamaBelakang,
		NoWA: input.NoWA, Alamat: input.Alamat, DaerahID: input.DaerahID, WilayahID: input.WilayahID,
	}, isAdminBool)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "")
		return
	}
	response.Success(c, http.StatusCreated, "User berhasil dibuat!", dto.FromUserAdmin(user))
}

func (h *AuthHandler) GetAllUserAdmin(c *gin.Context) {
	userID, _ := c.Get("userID")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	users, total, err := h.svc.GetAllUsers(userID.(string), limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", dto.FromUserAdminList(users), limit, offset, int(total))
}

func (h *AuthHandler) GetUserAuthAdmin(c *gin.Context) {
	userID, _ := c.Get("userID")
	user, err := h.svc.GetUserByID(userID.(string))
	if err != nil {
		response.Error(c, http.StatusNotFound, "User tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromUserAdmin(user))
}

func (h *AuthHandler) UpdateAdminGudang(c *gin.Context) {
	userID := c.Param("user_id")
	isAdmin, _ := c.Get("IsAdmin")
	if !isAdmin.(bool) {
		response.Error(c, http.StatusUnauthorized, "Tidak memiliki izin", "")
		return
	}
	var input struct {
		Email        string `json:"email"`
		Password     string `json:"password"`
		Role         string `json:"role"`
		Verified     bool   `json:"verified"`
		NamaDepan    string `json:"nama_depan"`
		NamaBelakang string `json:"nama_belakang"`
		NoWA         string `json:"no_wa"`
		Alamat       string `json:"alamat"`
		DaerahID     string `json:"daerah_id"`
		WilayahID    string `json:"wilayah_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Form kurang lengkap", err.Error())
		return
	}
	user, err := h.svc.UpdateUser(userID, service.RegisterInput{
		Email: input.Email, Password: input.Password, Role: input.Role,
		Verified: input.Verified, NamaDepan: input.NamaDepan, NamaBelakang: input.NamaBelakang,
		NoWA: input.NoWA, Alamat: input.Alamat, DaerahID: input.DaerahID, WilayahID: input.WilayahID,
	}, isAdmin.(bool))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "")
		return
	}
	response.Success(c, http.StatusOK, "Berhasil update!", dto.FromUserAdmin(user))
}

func (h *AuthHandler) UpdateUserAuth(c *gin.Context) {
	userIDVal, _ := c.Get("userID")
	userID := userIDVal.(string)
	var input struct {
		Email        string `json:"email"`
		Password     string `json:"password"`
		NamaDepan    string `json:"nama_depan"`
		NamaBelakang string `json:"nama_belakang"`
		NoWA         string `json:"no_wa"`
		Alamat       string `json:"alamat"`
		DaerahID     string `json:"daerah_id"`
		WilayahID    string `json:"wilayah_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Form kurang lengkap", err.Error())
		return
	}
	user, err := h.svc.UpdateUser(userID, service.RegisterInput{
		Email: input.Email, Password: input.Password,
		NamaDepan: input.NamaDepan, NamaBelakang: input.NamaBelakang,
		NoWA: input.NoWA, Alamat: input.Alamat,
		DaerahID: input.DaerahID, WilayahID: input.WilayahID,
	}, false)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "")
		return
	}
	response.Success(c, http.StatusOK, "Data berhasil diperbarui!", dto.FromUserAdmin(user))
}

func (h *AuthHandler) DeleteUser(c *gin.Context) {
	userID := c.Param("user_id")
	isAdmin, _ := c.Get("IsAdmin")
	if !isAdmin.(bool) {
		response.Error(c, http.StatusUnauthorized, "Tidak memiliki izin", "")
		return
	}
	if err := h.svc.DeleteUser(userID); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "User berhasil dihapus!", nil)
}

func (h *AuthHandler) InternalValidateToken(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token diperlukan"})
		return
	}
	claims, err := utils.ParseToken(req.Token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token tidak valid"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"user_id": claims.UserID, "role": claims.Role}})
}

// InternalGetAdminUserList - mirror gRPC UserDataList untuk komunikasi HTTP antar service
// POST /internal/auth/admin-user-list, body: {"user_ids": ["uuid1","uuid2",...]}
func (h *AuthHandler) InternalGetAdminUserList(c *gin.Context) {
	var req struct {
		UserIDs []string `json:"user_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_ids diperlukan"})
		return
	}
	if len(req.UserIDs) == 0 {
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"users": map[string]interface{}{}}})
		return
	}
	var users []entity.UserAdmin
	if err := h.db.Preload("DataUser").Preload("DataUser.Daerah").Preload("DataUser.Wilayah").
		Where("id IN ?", req.UserIDs).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	userMap := make(map[string]gin.H, len(users))
	for _, u := range users {
		userMap[u.ID.String()] = gin.H{
			"nama_depan":    u.DataUser.NamaDepan,
			"nama_belakang": u.DataUser.NamaBelakang,
			"no_wa":         u.DataUser.NoWA,
			"email":         u.Email,
			"alamat":        u.DataUser.Alamat,
			"nama_daerah":   u.DataUser.Daerah.NamaDaerah,
			"nama_wilayah":  u.DataUser.Wilayah.NamaWilayah,
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"users": userMap}})
}

func setAccessTokenCookie(c *gin.Context, token string) {
	secure, _ := strconv.ParseBool(os.Getenv("COOKIE_SECURE"))
	httpOnly, _ := strconv.ParseBool(os.Getenv("COOKIE_HTTP_ONLY"))
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     os.Getenv("COOKIE_NAME_ACCESS"),
		Value:    token,
		Path:     os.Getenv("COOKIE_PATH"),
		Domain:   os.Getenv("DOMAIN"),
		Expires:  time.Now().Add(15 * time.Minute),
		HttpOnly: httpOnly,
		Secure:   secure,
	})
}

func setRefreshTokenCookie(c *gin.Context, token string) {
	secure, _ := strconv.ParseBool(os.Getenv("COOKIE_SECURE"))
	httpOnly, _ := strconv.ParseBool(os.Getenv("COOKIE_HTTP_ONLY"))
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     os.Getenv("COOKIE_NAME_REFRESH"),
		Value:    token,
		Path:     os.Getenv("COOKIE_PATH"),
		Domain:   os.Getenv("DOMAIN"),
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: httpOnly,
		Secure:   secure,
	})
}
