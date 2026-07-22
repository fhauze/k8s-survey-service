package web

import (
	"api-survey/internal/usecase"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HomeHandler struct {
	usecase usecase.QuestionUsecase
}

func NewHomeHandler(usec *usecase.QuestionUsecase) *HomeHandler {
	return &HomeHandler{usecase: *usec}
}

func (h *HomeHandler) Index(ctx *gin.Context) {
	questions, err := h.usecase.GetAllQuestionRaw(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": fmt.Sprintf("Gagal mendapatkan data", err),
		})
		return
	}
	questionTree := usecase.TreeView(questions)
	fmt.Printf("%+v\n", questionTree[0])
	fmt.Println("Jumlah Subs:", len(questionTree[0].Subs))

	debugJSON, err := json.MarshalIndent(questionTree, "", "    ")
	if err == nil {
		// Cetak hasilnya ke terminal menggunakan log standar atau fmt
		fmt.Printf("\n--- ISI DATA QUESTION TREE ---\n%s\n-----------------------------\n\n", string(debugJSON))
	}

	ctx.HTML(http.StatusOK, "index.html", gin.H{
		"status":  "success",
		"message": "Okeeeee",
		"data":    usecase.TreeView(questions),
	})
}
