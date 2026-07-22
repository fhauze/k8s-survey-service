package handler

import (
	"api-survey/internal/domain"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// sebagai pengganti usecase untuk mapping ddata mana yang akan di expose
type QuestionUsecase interface {
	GetAllQuestion(ctx context.Context) ([]domain.ViewRootGroup, error)
}

// inisialisasi nama handler
type QuestionHandler struct {
	usecase QuestionUsecase
}

// buat constructor dari handler dan kebutuhan apa aja yang harus ada
// ketika memanggilnya
func NewQuestionHandler(qu QuestionUsecase) *QuestionHandler {
	return &QuestionHandler{usecase: qu}
}

func (h *QuestionHandler) GetAllQuestion(ginctx *gin.Context) {
	ctx, cancel := context.WithTimeout(ginctx.Request.Context(), 5*time.Second)
	defer cancel()

	questions, err := h.usecase.GetAllQuestion(ctx)
	if err != nil {
		ginctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ginctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Berhasil mengambil kuesioner bertingkat",
		"data":    questions,
	})

}

func (h *QuestionHandler) getRawQuestion(ginctx *gin.Context) {
	ctx, cancel := context.WithTimeout(ginctx.Request.Context(), 5*time.Second)
	defer cancel()

	questions, err := h.usecase.GetAllQuestion(ctx)
	if err != nil {
		return
	}

	ginctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Berhasil mendapatkan data..!",
		"data":    questions,
	})
}
