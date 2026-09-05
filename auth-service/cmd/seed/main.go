package main

import (
	"flag"
	"fmt"
	"log"

	"auth-service/internal/config"
	"auth-service/internal/entity"
	"auth-service/internal/logger"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	env := flag.String("env", "development", "Application environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.NewConfig()
	appLogger := logger.NewLogger(cfg.GinMode)
	defer appLogger.Sync()

	db := config.NewDB(cfg, appLogger)
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	appLogger.Info("Mulai seeding auth-service...")

	admins := []struct {
		Email     string
		Password  string
		Role      string
		NamaDepan string
	}{
		{"adminpusat@qmas.id", "Admin123@", "admin_pusat", "Admin Pusat"},
		{"admingudang@qmas.id", "Admin123@", "admin_gudang", "Admin Gudang"},
		{"adminpabrik@qmas.id", "Admin123@", "admin_pabrik", "Admin Pabrik"},
		{"adminmarketing@qmas.id", "Admin123@", "admin_marketing", "Admin Marketing"},
	}

	for _, a := range admins {
		var existing entity.UserAdmin
		if db.Where("email = ?", a.Email).First(&existing).Error == nil {
			log.Printf("  skip: %s (sudah ada)", a.Email)
			continue
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(a.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("gagal hash password: %v", err)
		}

		userID := uuid.New()
		user := entity.UserAdmin{
			ID:       userID,
			Email:    a.Email,
			Password: string(hashed),
			Role:     a.Role,
			Verified: true,
			IsAdmin:  true,
		}
		if err := db.Create(&user).Error; err != nil {
			log.Fatalf("gagal buat user %s: %v", a.Email, err)
		}

		dataUser := entity.DataUserAdmin{
			UserID:       userID,
			NamaDepan:    a.NamaDepan,
			NamaBelakang: "QMAS",
			NoWA:         "08000000000",
			WilayahID:    uuid.MustParse("4af6f583-3b8a-4266-b46f-7b6844c56d22"),
			DaerahID:     uuid.MustParse("e09db6b2-f83f-4c68-958c-6fb6785c0b83"),
		}
		if err := db.Create(&dataUser).Error; err != nil {
			log.Printf("  warning: gagal buat data user %s: %v", a.Email, err)
		}

		log.Printf("  ✓ %s (%s)", a.Email, a.Role)
	}

	// Benchmark ecommerce user untuk k6 testing
	benchEcomEmail := "benchmark@qmas.id"
	var existingEcom entity.UserEcommerce
	if db.Where("email = ?", benchEcomEmail).First(&existingEcom).Error == nil {
		log.Printf("  skip: %s (sudah ada)", benchEcomEmail)
	} else {
		hashed, err := bcrypt.GenerateFromPassword([]byte("Bench123@"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("gagal hash password ecommerce: %v", err)
		}
		benchUserID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
		benchUser := entity.UserEcommerce{
			ID:                benchUserID,
			Email:             benchEcomEmail,
			Password:          string(hashed),
			Role:              "ecommerce",
			Verified:          true,
			VerificationToken: "benchmark-verification-token",
		}
		if err := db.Create(&benchUser).Error; err != nil {
			log.Printf("  warning: gagal buat ecommerce benchmark user: %v", err)
		} else {
			benchDataUser := entity.DataUserEcommerce{
				ID:           uuid.MustParse("00000000-0000-0000-0000-000000000002"),
				UserID:       benchUserID,
				NamaDepan:    "Benchmark",
				NamaBelakang: "User",
				NoWA:         "08000000001",
				Alamat:       "Jl. Test No. 1",
				WilayahID:    uuid.MustParse("4af6f583-3b8a-4266-b46f-7b6844c56d22"),
				DaerahID:     uuid.MustParse("e09db6b2-f83f-4c68-958c-6fb6785c0b83"),
			}
			if err := db.Create(&benchDataUser).Error; err != nil {
				log.Printf("  warning: gagal buat data user benchmark: %v", err)
			}
			log.Printf("  ✓ %s (ecommerce, benchmark)", benchEcomEmail)
		}
	}

	appLogger.Info("Seeding auth-service selesai!")
}
