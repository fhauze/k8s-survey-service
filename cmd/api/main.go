package main

import (
	"database/sql"
	"fmt"
	"log"

	"api-survey/internal/config" // 1. Buka komentar import config ini
	"api-survey/internal/handler"
	"api-survey/internal/handler/middleware"
	"api-survey/internal/handler/web"
	"api-survey/internal/repository"
	"api-survey/internal/usecase"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/spf13/viper"
)

func main() {
	// set Global Config
	viper.SetConfigType("json")
	viper.AddConfigPath(".")
	viper.SetConfigName("app.config")
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Kesalahan dalam memuat konfigurasi : %s", err)
	}
	// get intenal config
	cfg := config.LoadConfig()
	dns := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUsername, cfg.DBPassword, cfg.DBDatabase)
	// db using origin dns
	db, err := sql.Open("postgres", dns)

	// 3. db connection
	// db, err := sql.Open("postgres", "user=fauzgabriel password=asalada123 dbname=agrodev sslmode=disable")
	if err != nil {
		log.Fatal("Gagal koneksi ke DB:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Gagal koneksi ke server PostgreSQL:", err)
	}
	// for SQLX to simplify Query data // base on which function use it
	sqlxDB := sqlx.NewDb(db, "postgres")
	defer sqlxDB.Close()

	// 4. Sekarang 'cfg' sudah terdefinisi dan bisa dimasukkan ke sini tanpa error
	tokenManager := middleware.NewTokenManager(cfg)

	// 5. Perakitan Dependency Injection
	userRepo := repository.NewUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase, tokenManager)

	surveyRepo := repository.NewSurveyRepository(db)
	surveyUsecase := usecase.NewSurveyUsecase(surveyRepo)
	surveyHandler := handler.NewSurveyHandler(surveyUsecase)
	questionHandler := handler.NewQuestionHandler(surveyUsecase)

	questionRepo := repository.NewQuestionRepository(db)
	questionUsecase := usecase.NewQuestionUsecase(questionRepo)
	homeHandler := web.NewHomeHandler(questionUsecase)

	// 6. Inisialisasi Gin Engine & Middleware CORS
	r := gin.New()
	r.Use(cors.Default())

	// 7. Daftarkan Rute API
	handler.MapRoutes(r, userHandler, tokenManager, surveyHandler, questionHandler, homeHandler)
	log.Printf("appName: %s", viper.GetString("appName"))
	// 8. Jalankan HTTP Server Gin
	log.Println("REST API menggunakan Gin berjalan di port :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Gagal menjalankan server Gin:", err)
	}
}
