package handler

import (
	"api-survey/internal/handler/middleware"

	"github.com/gin-gonic/gin"
)

func MapRoutes(
	r *gin.Engine,
	userHandler *UserHandler,
	tm *middleware.TokenManager,
	surveyHandler *SurveyHandler,
) {
	r.Use(gin.Logger(), gin.Recovery())

	v1 := r.Group("/api")
	{
		// Endpoint Publik
		v1.POST("/register", userHandler.Create)
		v1.POST("/login", userHandler.LoginUser)
		v1.POST("/refresh", userHandler.RefreshToken) // Endpoint untuk memperbarui token
		v1.GET("/users", userHandler.GetAll)          // Endpoint untuk mendapatkan semua user

		surveys := v1.Group("/surveys")
		{
			surveys.POST("/submit", surveyHandler.SubmitDraftHandler)
			v1.GET("/submissions", surveyHandler.GetAllSubmissionsHandler)
			v1.POST("/calculate/:id", surveyHandler.CalculateFinalizeHandler)
			v1.GET("/integration/:nik", surveyHandler.GetIntegrationHandler)

			// Anda bisa menambahkan rute integrasi Laravel di sini nanti
			// surveys.GET("/integration", surveyHandler.GetByNIK)
		}

		// Endpoint Terproteksi (Butuh validasi TokenManager)
		// protected := v1.Group("/users").Use(tm.AuthMiddleware())
		// {
		// 	protected.GET("/profile", userHandler.GetProfile)
		// }
	}
}
