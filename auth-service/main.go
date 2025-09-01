package main

import (
	"auth-service/config"
	"auth-service/gprcserver"
	"auth-service/routes"
	"auth-service/utils"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	time.Local = loc
	fmt.Println(time.Now())
	env := flag.String("env", "development", "Application environment (development|production)")
	flag.Parse()
	envFile := fmt.Sprintf(".env.%s", *env)

	if err := godotenv.Load(envFile); err != nil {
		log.Fatalf("Gagal load file %s: %v", envFile, err)
	}

	err := gprcserver.InitGRPCServer()
	if err != nil {
		log.Fatalf("gagal inisialisasi gRPC server: %v", err)
	}
	defer gprcserver.StopGRPCServer()
	go gprcserver.StartGRPCServer()
	config.InitGudangGRPCClient()
	defer config.CloseGudangGRPCClient()

	utils.InitJWT()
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
	routes.SetupRoutes(router)
	if err := router.Run("0.0.0.0:" + os.Getenv("PORT")); err != nil {
		log.Fatal("Failed to start server:", err)
	}
	// if err := router.RunTLS("0.0.0.0:"+os.Getenv("PORT"), "./192.168.1.53.pem", "./192.168.1.53-key.pem"); err != nil {
	// 	log.Fatal("Failed to start server:", err)
	// }
	select {}
}
