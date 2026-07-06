package usecase

import (
	"api-survey/internal/domain"
	"context"
	"errors"
	"time"
)

type SurveyUsecase struct {
	surveyRepo domain.SurveyRepository
}

func NewSurveyUsecase(surveyRepo domain.SurveyRepository) domain.SurveyUsecase {
	return &SurveyUsecase{
		surveyRepo: surveyRepo,
	}
}

func (su *SurveyUsecase) SubmitSurveyDraft(ctx context.Context, nik string, nama string, periode string, enumerator string, d2, d4, d6 map[string]interface{}) (*domain.SurveySubmission, error) {
	if nik == "" || nama == "" {
		return nil, errors.New("nik dan nama petani wajib diisi")
	}

	petani, err := su.surveyRepo.GetPetaniByNIK(ctx, nik)
	if err != nil {
		return nil, err
	}

	if petani == nil {
		petani = &domain.PetaniMaster{
			NIK:       nik,
			Nama:      nama,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		err = su.surveyRepo.CreatePetani(ctx, petani)
		if err != nil {
			return nil, err
		}
	}

	submission := &domain.SurveySubmission{
		PetaniMasterID: petani.ID,
		PeriodeSurvey:  periode,
		EnumeratorName: enumerator,
		Status:         "draft",
		CreatedAt:      time.Now(),
	}

	err = su.surveyRepo.CreateSubmission(ctx, submission)
	if err != nil {
		return nil, err
	}

	detail := &domain.SurveyDetail{
		SurveySubmissionID: submission.ID,
		DataD2:             d2,
		DataD4:             d4,
		DataD6:             d6,
		UpdatedAt:          time.Now(),
	}

	err = su.surveyRepo.SaveSurveyDetail(ctx, detail)
	if err != nil {
		return nil, err
	}

	return submission, nil
}

func (su *SurveyUsecase) CalculateAndFinalizeIndex(ctx context.Context, submissionID int) (*domain.SurveyAnalysisResult, error) {
	submission, err := su.surveyRepo.GetSubmissionByID(ctx, submissionID)
	if err != nil || submission == nil {
		return nil, errors.New("submission tidak ditemukan")
	}

	// Simulasi implementasi rumus pembobotan TEKAD v2.0
	mKapasitas := 80.0 // 25%
	kEkonomi := 70.0   // 20%
	pBudidaya := 75.0  // 20%
	kLembaga := 65.0   // 15%
	aKeuangan := 60.0  // 10%
	pPasar := 85.0     // 10%

	indeksTotal := (mKapasitas * 0.25) + (kEkonomi * 0.20) + (pBudidaya * 0.20) + (kLembaga * 0.15) + (aKeuangan * 0.10) + (pPasar * 0.10)

	segmen := "Pemula"
	if indeksTotal >= 80 {
		segmen = "Penggerak"
	} else if indeksTotal >= 70 {
		segmen = "Perintis"
	} else if indeksTotal >= 50 {
		segmen = "Pemerhati"
	}

	analysisResult := &domain.SurveyAnalysisResult{
		SurveySubmissionID:      submissionID,
		SkorMotivasiKapasitas:   mKapasitas,
		SkorKondisiEkonomi:      kEkonomi,
		SkorPraktikBudidaya:     pBudidaya,
		SkorKeterlibatanLembaga: kLembaga,
		SkorAksesKeuangan:       aKeuangan,
		SkorPosisiPasar:         pPasar,
		IndeksKesiapanTotal:     indeksTotal,
		Segmen:                  segmen,
		CalculatedAt:            time.Now(),
	}

	if err := su.surveyRepo.SaveAnalysisResult(ctx, analysisResult); err != nil {
		return nil, err
	}

	// Update status submission menjadi analyzed
	if err := su.surveyRepo.UpdateSubmissionStatus(ctx, submissionID, "analyzed"); err != nil {
		return nil, err
	}

	return analysisResult, nil
}

func (su *SurveyUsecase) GetIntegrationDataByNIK(ctx context.Context, nik string) (*domain.SurveyIntegrationPayload, error) {
	petani, err := su.surveyRepo.GetPetaniByNIK(ctx, nik)
	if err != nil || petani == nil {
		return nil, errors.New("data master petani tidak ditemukan")
	}

	// Karena model data detail terikat ke Submission, cari submission terbaru (dummy logic via ID/NIK)
	// Untuk demo, kita asumsikan mencari data detail berdasarkan profil petani yang terdaftar
	detail, err := su.surveyRepo.GetSurveyDetailBySubmissionID(ctx, petani.ID)
	if err != nil || detail == nil {
		return nil, errors.New("detail instrumen survey belum diisi untuk petani ini")
	}

	// Penyusunan DTO SurveyIntegrationPayload yang siap dikonsumsi Laravel
	payload := &domain.SurveyIntegrationPayload{
		Metadata: map[string]interface{}{
			"source_app":   "Golang-Survey-v2",
			"instrument_v": "TEKAD v2.0",
			"sync_at":      time.Now().Format(time.RFC3339),
		},
		Profile: map[string]string{
			"nik":     petani.NIK,
			"nama":    petani.Nama,
			"telepon": petani.Telepon,
			"alamat":  petani.Alamat,
		},
		// Ekstraksi array data dari instrumen dinamis map (D2, D4, D6)
		Lahans: []map[string]interface{}{
			{"luas_lahan": detail.DataD2["luas_hektar"], "kepemilikan": detail.DataD2["status_kepemilikan"]},
		},
		Tanamans: []map[string]interface{}{
			{"komoditas": detail.DataD4["komoditas_utama"], "estimasi_panen_kg": detail.DataD6["panen_terakhir"]},
		},
	}

	return payload, nil
}

func (su *SurveyUsecase) GetSubmissionsAll(ctx context.Context) ([]*domain.SurveySubmission, error) {
	submissions, err := su.surveyRepo.GetSubmissionAll(ctx)
	if err != nil {
		return nil, err
	}
	return submissions, nil
}
