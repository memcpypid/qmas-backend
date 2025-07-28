package main

import (
	"flag"
	"fmt"
	"gudang-service/auth-service/proto"
	"gudang-service/config"
	"gudang-service/routes"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("❌ Gagal konek ke AuthService: %v", err)
	}
	defer conn.Close()

	authClient := proto.NewAuthServiceClient(conn)
	env := flag.String("env", "development", "Application environment (development|production)")
	flag.Parse()
	envFile := fmt.Sprintf(".env.%s", *env)
	if err := godotenv.Load(envFile); err != nil {
		log.Fatalf("Gagal load file %s: %v", envFile, err)
	}
	config.InitAesKey()
	gin.SetMode(os.Getenv("GIN_MODE"))
	router := gin.Default()
	corsConfig := cors.Config{
		AllowOrigins:     []string{os.Getenv("ORIGIN")},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "Accept", "Cache-Control", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}
	router.Use(cors.New(corsConfig))
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	config.ConnectDatabase()
	routes.SetupRoutes(authClient, router)
	if err := router.Run("0.0.0.0:" + os.Getenv("PORT")); err != nil {
		log.Fatal("Failed to start server:", err)
	}
	// if err := router.RunTLS("192.168.1.53:"+os.Getenv("PORT"), "./cert/localhost.pem", "./cert/localhost-key.pem"); err != nil {
	// 	log.Fatal("Failed to start server:", err)
	// }
}
