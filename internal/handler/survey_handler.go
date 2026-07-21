package handler

import (
	"api-survey/internal/domain"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SubmitSurveyRequest struct {
	NIK        string                 `json:"nik" binding:"required,len=16"`
	Nama       string                 `json:"nama" binding:"required"`
	Periode    string                 `json:"periode_survey" binding:"required"`
	Enumerator string                 `json:"enumerator_name" binding:"required"`
	DataD2     map[string]interface{} `json:"data_d2" binding:"required"`
	DataD4     map[string]interface{} `json:"data_d4" binding:"required"`
	DataD6     map[string]interface{} `json:"data_d6" binding:"required"`
}

type BaseResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type SurveyHandler struct {
	surveyUsecase domain.SurveyUsecase
}

func NewSurveyHandler(su domain.SurveyUsecase) *SurveyHandler {
	return &SurveyHandler{
		surveyUsecase: su,
	}
}

// POST /api/survey/submit
func (h *SurveyHandler) SubmitDraftHandler(c *gin.Context) {
	var req SubmitSurveyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, BaseResponse{
			Status:  "error",
			Message: "Validasi data gagal atau format JSON tidak valid: " + err.Error(),
		})
		return
	}

	submission, err := h.surveyUsecase.SubmitSurveyDraft(
		c.Request.Context(),
		req.NIK,
		req.Nama,
		req.Periode,
		req.Enumerator,
		req.DataD2,
		req.DataD4,
		req.DataD6,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, BaseResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, BaseResponse{
		Status:  "success",
		Message: "Draf survey PROGRAM TEKAD v2.0 berhasil disimpan",
		Data: gin.H{
			"submission_id":  submission.ID,
			"status_survey":  submission.Status,
			"periode_survey": submission.PeriodeSurvey,
		},
	})
}

// POST /api/survey/calculate/:id
func (h *SurveyHandler) CalculateFinalizeHandler(c *gin.Context) {
	idParam := c.Param("id")
	submissionID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, BaseResponse{
			Status:  "error",
			Message: "ID submission harus berupa angka integer valid",
		})
		return
	}

	analysisResult, err := h.surveyUsecase.CalculateAndFinalizeIndex(c.Request.Context(), submissionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, BaseResponse{
			Status:  "error",
			Message: "Gagal memproses kalkulasi rumus: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, BaseResponse{
		Status:  "success",
		Message: "Kalkulasi rumus pembobotan TEKAD v2.0 sukses difinalisasi",
		Data:    analysisResult,
	})
}

// GET /api/survey/integration/:nik
func (h *SurveyHandler) GetIntegrationHandler(c *gin.Context) {
	nik := c.Param("nik")
	if len(nik) != 16 {
		c.JSON(http.StatusBadRequest, BaseResponse{
			Status:  "error",
			Message: "NIK tidak valid, harus berjumlah tepat 16 digit",
		})
		return
	}

	integrationPayload, err := h.surveyUsecase.GetIntegrationDataByNIK(c.Request.Context(), nik)
	if err != nil {
		c.JSON(http.StatusNotFound, BaseResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, BaseResponse{
		Status:  "success",
		Message: "Sinkronisasi struktur payload integrasi Laravel berhasil ditarik",
		Data:    integrationPayload,
	})
}

// GET /api/survey/submissions
func (h *SurveyHandler) GetAllSubmissionsHandler(c *gin.Context) {
	submissions, err := h.surveyUsecase.GetSubmissionsAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, BaseResponse{
			Status:  "error",
			Message: "Gagal mengambil daftar seluruh submission: " + err.Error(),
		})
		return
	}

	// Jika data masih kosong di database, kembalikan array kosong [] bukan null
	if submissions == nil {
		submissions = []*domain.SurveySubmission{}
	}

	c.JSON(http.StatusOK, BaseResponse{
		Status:  "success",
		Message: "Seluruh daftar submission berhasil ditarik",
		Data:    submissions,
	})
}

func (h *SurveyHandler) GetAllQuestion(c *gin.Context) {
	questions, err := h.surveyUsecase.GetAllQuestion(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, BaseResponse{
			Status:  "error",
			Message: "Keslahan di Server",
		})
		return
	}

	c.JSON(http.StatusOK, BaseResponse{
		Status:  "success",
		Message: "Berhasil mendapatkan data",
		Data:    questions,
	})
}
