package middleware

import (
	"context"
	"fmt"
	"gudang-service/auth-service/proto"
	pb "gudang-service/auth-service/proto"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(client proto.AuthServiceClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Println("🔒 Memulai validasi token via gRPC...")

		accessToken, err := c.Cookie(os.Getenv("COOKIE_NAME_ACCESS"))
		if err != nil || accessToken == "" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Token tidak ditemukan di cookie"})
			c.Abort()
			return
		}

		token := strings.TrimPrefix(accessToken, "Bearer ")
		resp, err := client.ValidateAccessToken(context.Background(), &pb.ValidateRequest{
			Token: token,
		})

		if err != nil {
			log.Println("❌ Validasi token gagal:", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
			return
		}

		log.Println("✅ Token valid untuk user:", resp.UserId)
		fmt.Println(resp)
		c.Set("user_id", resp.UserId)
		c.Set("role", resp.Role)
		c.Next()
	}
}
