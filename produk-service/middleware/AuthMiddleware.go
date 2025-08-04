package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	pb "produk-service/auth-service/proto"
	"produk-service/config"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(c *gin.Context) {
	//log.Println(" Memulai validasi token via gRPC...")

	accessToken, err := c.Cookie(os.Getenv("COOKIE_NAME_ACCESS"))
	if err != nil || accessToken == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Token tidak ditemukan di cookie"})
		c.Abort()
		return
	}

	token := strings.TrimPrefix(accessToken, "Bearer ")
	resp, err := config.AuthGRPCClient.ValidateAccessToken(context.Background(), &pb.ValidateRequest{
		Token: token,
	})

	if err != nil {
		log.Println(" Validasi token gagal:", err)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	log.Println("Token valid untuk user:", resp.UserId)
	fmt.Println(resp)
	c.Set("user_id", resp.UserId)
	c.Set("role", resp.Role)
	c.Next()
}
