package domain

import (
	"context"
	"time"
)

// PetaniMaster adalah entitas inti untuk data baseline petani
type PetaniMaster struct {
	ID        int
	NIK       string // Kunci utama integrasi dengan Laravel
	Nama      string
	Telepon   string
	Alamat    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SurveySubmission merepresentasikan sesi survey per periode
type SurveySubmission struct {
	ID             int
	PetaniMasterID int
	PeriodeSurvey  string // Contoh: "Mei 2026"
	EnumeratorName string
	Status         string // draft, submitted, analyzed
	SubmittedAt    *time.Time
	CreatedAt      time.Time
}

// SurveyDetail menyimpan data jawaban mentah (raw data instrumen)
type SurveyDetail struct {
	ID                 int
	SurveySubmissionID int
	// Menggunakan map agar tetap fleksibel menampung variasi field instrumen D2, D4, D6
	DataD2            map[string]interface{}
	DataD4            map[string]interface{}
	DataD6            map[string]interface{}
	CatatanKualitatif string
	UpdatedAt         time.Time
}

// SurveyAnalysisResult menyimpan hasil kalkulasi skor akhir program TEKAD
type SurveyAnalysisResult struct {
	ID                      int
	SurveySubmissionID      int
	SkorMotivasiKapasitas   float64 // 25%
	SkorKondisiEkonomi      float64 // 20%
	SkorPraktikBudidaya     float64 // 20%
	SkorKeterlibatanLembaga float64 // 15%
	SkorAksesKeuangan       float64 // 10%
	SkorPosisiPasar         float64 // 10%
	IndeksKesiapanTotal     float64 // Skor Akhir 1-5
	Segmen                  string  // Penggerak, Perintis, Pemerhati, Pemula
	CalculatedAt            time.Time
}

// SurveyIntegrationPayload adalah struktur DTO khusus untuk merespons request dari Laravel
type SurveyIntegrationPayload struct {
	Metadata map[string]interface{}   `json:"survey_metadata"`
	Profile  map[string]string        `json:"profile"`
	Lahans   []map[string]interface{} `json:"lahans"`
	Tanamans []map[string]interface{} `json:"tanamans"`
}

type SurveyRepository interface {
	// Petani Master Operations
	CreatePetani(ctx context.Context, petani *PetaniMaster) error
	GetPetaniByNIK(ctx context.Context, nik string) (*PetaniMaster, error)

	// Submission & Details Operations
	CreateSubmission(ctx context.Context, submission *SurveySubmission) error
	GetSubmissionAll(ctx context.Context) ([]*SurveySubmission, error) // all survey submissions
	GetSubmissionByID(ctx context.Context, id int) (*SurveySubmission, error)
	UpdateSubmissionStatus(ctx context.Context, id int, status string) error

	SaveSurveyDetail(ctx context.Context, detail *SurveyDetail) error
	GetSurveyDetailBySubmissionID(ctx context.Context, submissionID int) (*SurveyDetail, error)

	// Analysis Operations
	SaveAnalysisResult(ctx context.Context, result *SurveyAnalysisResult) error
	GetAnalysisResultBySubmissionID(ctx context.Context, submissionID int) (*SurveyAnalysisResult, error)
}

type SurveyUsecase interface {
	SubmitSurveyDraft(ctx context.Context, nik string, nama string, periode string, enumerator string, d2, d4, d6 map[string]interface{}) (*SurveySubmission, error)

	// Proses kalkulasi otomatis indeks kesiapan TEKAD v2.0 oleh analis/sistem
	CalculateAndFinalizeIndex(ctx context.Context, submissionID int) (*SurveyAnalysisResult, error)

	GetSubmissionsAll(ctx context.Context) ([]*SurveySubmission, error)
	// Endpoint Utama Integrasi Laravel: Mencari data berdasarkan NIK dan menyusunnya
	// langsung ke format profile, lahan, dan tanaman yang siap di-consume Laravel
	GetIntegrationDataByNIK(ctx context.Context, nik string) (*SurveyIntegrationPayload, error)
}
