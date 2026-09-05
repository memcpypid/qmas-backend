package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

type tokenClaims struct {
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	IsAdmin bool   `json:"is_admin"`
	Session string `json:"session"`
	jwt.RegisteredClaims
}

// sessionCacheTTL: berapa lama session valid disimpan di memori sebelum re-check Redis.
// Nilai 30 detik berarti session revoke dideteksi dalam max 30 detik — trade-off
// yang wajar untuk mengurangi Redis I/O secara drastis di bawah beban tinggi.
const sessionCacheTTL = 30 * time.Second

type cachedSession struct {
	session   redisSession
	expiresAt time.Time
}

// localSessionCache menyimpan session yang sudah divalidasi dari Redis.
// sync.Map aman untuk concurrent read/write tanpa mutex eksplisit.
var localSessionCache sync.Map

func getCachedSession(sessionID string) (redisSession, bool) {
	v, ok := localSessionCache.Load(sessionID)
	if !ok {
		return redisSession{}, false
	}
	c := v.(cachedSession)
	if time.Now().After(c.expiresAt) {
		localSessionCache.Delete(sessionID)
		return redisSession{}, false
	}
	return c.session, true
}

func setCachedSession(sessionID string, s redisSession) {
	localSessionCache.Store(sessionID, cachedSession{
		session:   s,
		expiresAt: time.Now().Add(sessionCacheTTL),
	})
}

// JWTAuth validates the JWT cookie and injects X-User-* headers into the forwarded request.
// If no cookie is present, or the cookie is present but invalid/expired, the request still
// passes through with no X-User-* headers set — downstream services enforce their own auth
// for routes that need it. The gateway must never reject here: public routes (login,
// refresh-token, and other unauthenticated endpoints) would otherwise become permanently
// unreachable for any client still carrying a stale/expired access-token cookie.
type redisSession struct {
	UserID   string `json:"UserID"`
	IsActive bool   `json:"IsActive"`
}

var publicExact = map[string][]string{
	http.MethodGet: {
		"/health",
		"/api/produk/foto",
		"/api/berita-content",
		"/api/push/vapid-key",
		"/api/wilayah",
		"/api/daerah",
	},
	http.MethodPost: {
		"/api/user/_login",
		"/api/refresh-token",
		"/api/ecommerce/_login",
		"/api/ecommerce/refresh-token",
		"/api/ecommerce/user/_register",
		"/api/ecommerce/verify",
		"/api/wilayah/import",
		"/api/daerah",
	},
}

var publicPrefix = []string{
	"/storage/",
	"/uploads/",
	"/api/berita-content/",
}

func isPublicRequest(method, path string) bool {
	for _, p := range publicExact[method] {
		if path == p {
			return true
		}
	}
	if method == http.MethodGet {
		for _, prefix := range publicPrefix {
			if strings.HasPrefix(path, prefix) {
				return true
			}
		}
	}
	return false
}

func JWTAuth(redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Identity headers are owned exclusively by the gateway. Never trust values
		// supplied by an internet-facing client, including on public routes.
		c.Request.Header.Del("X-User-ID")
		c.Request.Header.Del("X-User-Role")
		c.Request.Header.Del("X-User-IsAdmin")
		c.Request.Header.Del("X-Session-ID")

		if isPublicRequest(c.Request.Method, c.Request.URL.Path) {
			c.Next()
			return
		}

		cookieName := os.Getenv("COOKIE_NAME_ACCESS")
		secret := []byte(os.Getenv("JWT_SECRET"))

		tokenStr, err := c.Cookie(cookieName)
		if err != nil || strings.TrimSpace(tokenStr) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		parsed, err := jwt.ParseWithClaims(tokenStr, &tokenClaims{}, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return secret, nil
		})
		if err != nil {
			// 403 for expired tokens: frontend interceptor will call refresh-token then retry.
			// 401 for all other failures (tampered/invalid signature).
			if errors.Is(err, jwt.ErrTokenExpired) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "token kedaluwarsa"})
			} else {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token tidak valid"})
			}
			return
		}
		if !parsed.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token tidak valid"})
			return
		}

		claims, ok := parsed.Claims.(*tokenClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "claims token tidak valid"})
			return
		}

		session, hit := getCachedSession(claims.Session)
		if !hit {
			// Cache miss — ambil dari Redis
			payload, redisErr := redisClient.Get(c.Request.Context(), "auth:session:"+claims.Session).Bytes()
			if redisErr != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session tidak aktif"})
				return
			}
			if json.Unmarshal(payload, &session) != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session tidak valid"})
				return
			}
			setCachedSession(claims.Session, session)
		}
		if !session.IsActive || session.UserID != claims.UserID {
			// Invalidasi cache jika session tidak valid
			localSessionCache.Delete(claims.Session)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session tidak valid"})
			return
		}

		isAdmin := "false"
		if claims.IsAdmin {
			isAdmin = "true"
		}
		c.Request.Header.Set("X-User-ID", claims.UserID)
		c.Request.Header.Set("X-User-Role", claims.Role)
		c.Request.Header.Set("X-User-IsAdmin", isAdmin)
		c.Request.Header.Set("X-Session-ID", claims.Session)
		c.Next()
	}
}
