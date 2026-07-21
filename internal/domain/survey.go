package domain

import (
	"context"
	"time"
)

type MasterSurvey struct {
	nik             string
	nama            string
	periode_survey  time.Time
	enumerator_name string
	k3_1, k3_4, k3_5, k3_6, k3_7,
	k2_5, k2_8, k2_9, k2_11, k2_3_and_k2_7,
	d2_k2_3, d2_k2_4, d2_k2_5, d2_k2_6, d2_k2_6b, d2_k2_7, d2_k2_8, d2_k3_1, d2_k3_5,
	d4_k4_2, d4_k4_3, d4_k4_4, d4_k5_1, d4_k5_2, d4_k5_3, d4_k5_4_5, d4_k6_3,
	d4_k6_5_ijon, d4_k6_5_bebas, d6_k1_6, d6_k4_1, d2_k3_8, d6_k5_1 int
	biaya_produksi_d2, pendapatan_tani_d4 float64
	catatan_kualitatif                    string
}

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
	GetAllQuestion(ctx context.Context) ([]MasterQuestion, error)
	// GetQuestions(ctx context.Context) ([]MasterQuestion, error)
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
	GetAllQuestion(ctx context.Context) ([]ViewRootGroup, error)
	// Endpoint Utama Integrasi Laravel: Mencari data berdasarkan NIK dan menyusunnya
	// langsung ke format profile, lahan, dan tanaman yang siap di-consume Laravel
	GetIntegrationDataByNIK(ctx context.Context, nik string) (*SurveyIntegrationPayload, error)
}
