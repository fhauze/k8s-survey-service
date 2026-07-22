package handler

import (
	"api-survey/internal/handler/middleware"
	"api-survey/internal/handler/web"

	"github.com/gin-gonic/gin"
)

func MapRoutes(
	r *gin.Engine,
	userHandler *UserHandler,
	tm *middleware.TokenManager,
	surveyHandler *SurveyHandler,
	questionHandler *QuestionHandler,
	homeHandler *web.HomeHandler, // Web HAndler
) {
	r.Use(gin.Logger(), gin.Recovery())

	r.LoadHTMLGlob("web/templates/*")

	webRoutes := r.Group("/")
	{
		webRoutes.GET("/", homeHandler.Index)
	}

	v1 := r.Group("/api/survey/v1")
	{
		// Endpoint Publik
		v1.POST("/register", userHandler.Create)
		v1.POST("/login", userHandler.LoginUser)
		v1.POST("/refresh", userHandler.RefreshToken) // Endpoint untuk memperbarui token
		v1.GET("/users", userHandler.GetAll)
		v1.GET("/questions", surveyHandler.GetAllQuestion) // Endpoint untuk mendapatkan semua user
		v1.GET("questions/raw", questionHandler.getRawQuestion)
		v1.GET("/questions/tree", questionHandler.GetAllQuestion)

		surveys := v1.Group("/surveys")
		{
			surveys.GET("/questions", surveyHandler.GetAllQuestion)
			surveys.POST("/submit", surveyHandler.SubmitDraftHandler)
			surveys.GET("/submissions", surveyHandler.GetAllSubmissionsHandler)
			surveys.POST("/calculate/:id", surveyHandler.CalculateFinalizeHandler)
			surveys.GET("/integration/:nik", surveyHandler.GetIntegrationHandler)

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
