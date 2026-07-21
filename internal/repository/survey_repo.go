package repository

import (
	"api-survey/internal/domain"
	"context"
	"database/sql"
	"encoding/json"

	"github.com/jmoiron/sqlx"
)

type SurveyRepository struct {
	database *sql.DB
}

func NewSurveyRepository(database *sql.DB) domain.SurveyRepository {
	return &SurveyRepository{database: database}
}

func (r *SurveyRepository) GetAllQuestion(ctx context.Context) ([]domain.MasterQuestion, error) {
	var questions []domain.MasterQuestion
	query := "SELECT * FROM master_question"
	sqlxDB := sqlx.NewDb(r.database, "postgres")
	err := sqlxDB.SelectContext(ctx, &questions, query)

	if err != nil {
		return nil, err
	}

	/*
		Select menggunakan HasNext
	*/
	// rows, err := r.database.QueryContext(ctx, query)
	// if err != nil {
	// 	return nil, err
	// }
	// defer rows.Close()
	// var questions []domain.MasterQuestion

	// for rows.Next() {
	// 	var sub domain.MasterQuestion
	// 	err := rows.Scan(&sub.Id, &sub.Root, &sub.Sub, &sub.Category, &sub.Code, &sub.Question)
	// 	if err != nil {
	// 		return nil, err
	// 	}

	// 	questions = append(questions, sub)
	// }

	// if err = rows.Err(); err != nil {
	// 	return nil, err
	// }

	return questions, nil

}

func (r *SurveyRepository) CreatePetani(ctx context.Context, petani *domain.PetaniMaster) error {
	// FIX: Ditambahkan $6 agar jumlah kolom (6) pas dengan parameter
	query := "INSERT INTO petani_master (nik, nama, telepon, alamat, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id"
	err := r.database.QueryRowContext(ctx, query, petani.NIK, petani.Nama, petani.Telepon, petani.Alamat, petani.CreatedAt, petani.UpdatedAt).Scan(&petani.ID)
	return err
}

func (r *SurveyRepository) GetPetaniByNIK(ctx context.Context, nik string) (*domain.PetaniMaster, error) {
	query := "SELECT id, nik, nama, telepon, alamat, created_at, updated_at FROM petani_master WHERE nik = $1"
	row := r.database.QueryRowContext(ctx, query, nik)

	var petani domain.PetaniMaster
	err := row.Scan(&petani.ID, &petani.NIK, &petani.Nama, &petani.Telepon, &petani.Alamat, &petani.CreatedAt, &petani.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &petani, nil
}

func (r *SurveyRepository) GetSubmissionAll(ctx context.Context) ([]*domain.SurveySubmission, error) {
	query := "SELECT id, petani_master_id, periode_survey, enumerator_name, status, submitted_at, created_at FROM survey_submission ORDER BY created_at DESC"

	rows, err := r.database.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var submissions []*domain.SurveySubmission
	for rows.Next() {
		var sub domain.SurveySubmission
		err := rows.Scan(&sub.ID, &sub.PetaniMasterID, &sub.PeriodeSurvey, &sub.EnumeratorName, &sub.Status, &sub.SubmittedAt, &sub.CreatedAt)
		if err != nil {
			return nil, err
		}
		submissions = append(submissions, &sub)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return submissions, nil
}

func (r *SurveyRepository) CreateSubmission(ctx context.Context, submission *domain.SurveySubmission) error {
	query := "INSERT INTO survey_submission (petani_master_id, periode_survey, enumerator_name, status, submitted_at, created_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id"
	err := r.database.QueryRowContext(ctx, query, submission.PetaniMasterID, submission.PeriodeSurvey, submission.EnumeratorName, submission.Status, submission.SubmittedAt, submission.CreatedAt).Scan(&submission.ID)
	return err
}

func (r *SurveyRepository) GetSubmissionByID(ctx context.Context, id int) (*domain.SurveySubmission, error) {
	query := "SELECT id, petani_master_id, periode_survey, enumerator_name, status, submitted_at, created_at FROM survey_submission WHERE id = $1"
	row := r.database.QueryRowContext(ctx, query, id)

	var submission domain.SurveySubmission
	err := row.Scan(&submission.ID, &submission.PetaniMasterID, &submission.PeriodeSurvey, &submission.EnumeratorName, &submission.Status, &submission.SubmittedAt, &submission.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &submission, nil
}

func (r *SurveyRepository) UpdateSubmissionStatus(ctx context.Context, id int, status string) error {
	query := "UPDATE survey_submission SET status = $1 WHERE id = $2"
	_, err := r.database.ExecContext(ctx, query, status, id)
	return err
}

func (r *SurveyRepository) SaveSurveyDetail(ctx context.Context, detail *domain.SurveyDetail) error {
	d2JSON, err := json.Marshal(detail.DataD2)
	if err != nil {
		return err
	}
	d4JSON, err := json.Marshal(detail.DataD4)
	if err != nil {
		return err
	}
	d6JSON, err := json.Marshal(detail.DataD6)
	if err != nil {
		return err
	}

	query := "INSERT INTO survey_detail (survey_submission_id, data_d2, data_d4, data_d6, catatan_kualitatif, updated_at) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (survey_submission_id) DO UPDATE SET data_d2 = $2, data_d4 = $3, data_d6 = $4, catatan_kualitatif = $5, updated_at = $6"
	_, err = r.database.ExecContext(ctx, query, detail.SurveySubmissionID, d2JSON, d4JSON, d6JSON, detail.CatatanKualitatif, detail.UpdatedAt)
	return err
}

func (r *SurveyRepository) GetSurveyDetailBySubmissionID(ctx context.Context, submissionID int) (*domain.SurveyDetail, error) {
	query := "SELECT id, survey_submission_id, data_d2, data_d4, data_d6, catatan_kualitatif, updated_at FROM survey_detail WHERE survey_submission_id = $1"
	row := r.database.QueryRowContext(ctx, query, submissionID)

	var detail domain.SurveyDetail
	var d2Raw, d4Raw, d6Raw []byte

	err := row.Scan(&detail.ID, &detail.SurveySubmissionID, &d2Raw, &d4Raw, &d6Raw, &detail.CatatanKualitatif, &detail.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(d2Raw, &detail.DataD2); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(d4Raw, &detail.DataD4); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(d6Raw, &detail.DataD6); err != nil {
		return nil, err
	}

	return &detail, nil
}

func (r *SurveyRepository) SaveAnalysisResult(ctx context.Context, result *domain.SurveyAnalysisResult) error {
	query := "INSERT INTO survey_analysis_result (survey_submission_id, skor_motivasi_kapasitas, skor_kondisi_ekonomi, skor_praktik_budidaya, skor_keterlibatan_lembaga, skor_akses_keuangan, skor_posisi_pasar, indeks_kesiapan_total, segmen, calculated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (survey_submission_id) DO UPDATE SET skor_motivasi_kapasitas = $2, skor_kondisi_ekonomi = $3, skor_praktik_budidaya = $4, skor_keterlibatan_lembaga = $5, skor_akses_keuangan = $6, skor_posisi_pasar = $7, indeks_kesiapan_total = $8, segmen = $9, calculated_at = $10"
	_, err := r.database.ExecContext(ctx, query, result.SurveySubmissionID, result.SkorMotivasiKapasitas, result.SkorKondisiEkonomi, result.SkorPraktikBudidaya, result.SkorKeterlibatanLembaga, result.SkorAksesKeuangan, result.SkorPosisiPasar, result.IndeksKesiapanTotal, result.Segmen, result.CalculatedAt)
	return err
}

func (r *SurveyRepository) GetAnalysisResultBySubmissionID(ctx context.Context, submissionID int) (*domain.SurveyAnalysisResult, error) {
	query := "SELECT id, survey_submission_id, skor_motivasi_kapasitas, skor_kondisi_ekonomi, skor_praktik_budidaya, skor_keterlibatan_lembaga, skor_akses_keuangan, skor_posisi_pasar, indeks_kesiapan_total, segmen, calculated_at FROM survey_analysis_result WHERE survey_submission_id = $1"
	row := r.database.QueryRowContext(ctx, query, submissionID)

	var result domain.SurveyAnalysisResult
	err := row.Scan(&result.ID, &result.SurveySubmissionID, &result.SkorMotivasiKapasitas, &result.SkorKondisiEkonomi, &result.SkorPraktikBudidaya, &result.SkorKeterlibatanLembaga, &result.SkorAksesKeuangan, &result.SkorPosisiPasar, &result.IndeksKesiapanTotal, &result.Segmen, &result.CalculatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}
