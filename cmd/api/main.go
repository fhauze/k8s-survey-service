package main

import (
	"database/sql"
	"fmt"
	"log"

	"api-survey/internal/config" // 1. Buka komentar import config ini
	"api-survey/internal/handler"
	"api-survey/internal/handler/middleware"
	"api-survey/internal/repository"
	"api-survey/internal/usecase"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// 2. Buka komentar ini agar variabel 'cfg' benar-benar dibuat dan diisi
	// (Sesuaikan dengan fungsi load config yang sebenarnya di proyek Anda)
	cfg := config.LoadConfig()
	dns := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUsername, cfg.DBPassword, cfg.DBDatabase)
	db, err := sql.Open("postgres", dns)

	// 3. Koneksi Database
	// db, err := sql.Open("postgres", "user=fauzgabriel password=asalada123 dbname=agrodev sslmode=disable")
	if err != nil {
		log.Fatal("Gagal koneksi ke DB:", err)
	}
	defer db.Close()

	// 4. Sekarang 'cfg' sudah terdefinisi dan bisa dimasukkan ke sini tanpa error
	tokenManager := middleware.NewTokenManager(cfg)

	// 5. Perakitan Dependency Injection
	userRepo := repository.NewUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase, tokenManager)
	surveyRepo := repository.NewSurveyRepository(db)
	surveyUsecase := usecase.NewSurveyUsecase(surveyRepo)
	surveyHandler := handler.NewSurveyHandler(surveyUsecase)

	// 6. Inisialisasi Gin Engine & Middleware CORS
	r := gin.New()
	r.Use(cors.Default())

	// 7. Daftarkan Rute API
	handler.MapRoutes(r, userHandler, tokenManager, surveyHandler)

	// 8. Jalankan HTTP Server Gin
	log.Println("REST API menggunakan Gin berjalan di port :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Gagal menjalankan server Gin:", err)
	}
}
