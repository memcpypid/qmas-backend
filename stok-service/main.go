package main

import (
	"flag"
	"fmt"
	"time"

	"stok-service/config"
	"stok-service/grpcserver"
	"stok-service/routes"

	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/robfig/cron/v3"
)

func main() {
	//INIT TIME
	loc, _ := time.LoadLocation("Asia/Jakarta")
	time.Local = loc
	fmt.Println(time.Now())
	//CREATE CRONJOB
	jakartaTime, _ := time.LoadLocation("Asia/Jakarta")
	scheduler := cron.New(cron.WithLocation(jakartaTime))
	defer scheduler.Stop()
	// menit jam tanggal bulan hari
	scheduler.AddFunc("59 23 * * *", func() {
		config.GenerateStokBesok()
	})
	go scheduler.Start()
	//ENV
	env := flag.String("env", "development", "Application environment (development|production)")
	flag.Parse()
	envFile := fmt.Sprintf(".env.%s", *env)
	if err := godotenv.Load(envFile); err != nil {
		log.Fatalf("Gagal load file %s: %v", envFile, err)
	}
	config.ConnectDatabase()
	//GRPCCLIENT
	config.InitAuthGRPCClient()
	config.InitProdukGRPCClient()
	config.InitGudangGRPCClient()
	defer config.CloseProdukGRPCClient()
	defer config.CloseAuthGRPCClient()
	defer config.CloseGudangGRPCClient()
	config.InitAesKey()
	go grpcserver.StartGRPCServerStok()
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
	routes.SetupRoutes(router)
	if err := router.Run("0.0.0.0:" + os.Getenv("PORT")); err != nil {
		log.Fatal("Failed to start server:", err)
	}
	// if err := router.RunTLS("0.0.0.0:"+os.Getenv("PORT"), "./192.168.1.53.pem", "./192.168.1.53-key.pem"); err != nil {
	// 	log.Fatal("Failed to start server:", err)
	// }
}
