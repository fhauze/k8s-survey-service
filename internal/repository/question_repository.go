package repository

import (
	"api-survey/internal/domain"
	"context"
	"database/sql"
)

// init base contructoe
type QuestionRepository struct {
	database *sql.DB
}

// implement constructor
func NewQuestionRepository(db *sql.DB) domain.IQuestionRepository {
	return &QuestionRepository{database: db}
}

func (r *QuestionRepository) GetAllQuestion(ctx context.Context) ([]*domain.MasterQuestion, error) {
	query := "SELECT * QUESTION"
	rows, err := r.database.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var questions []*domain.MasterQuestion
	for rows.Next() {
		var r domain.MasterQuestion
		err := rows.Scan(&r.Id, &r.Root, &r.Sub, &r.Category, &r.Code, &r.Question)

		if err != nil {
			return nil, err
		}
		questions = append(questions, &r)
	}
	return questions, nil
}

func (r *QuestionRepository) GetAllQuestionRaw(ctx context.Context) ([]domain.MasterQuestion, error) {
	query := "SELECT * QUESTION"
	rows, err := r.database.Query(query)
	if err != nil {
		return domain.GetDefaultQuestionRaw(), err
	}
	defer rows.Close()

	var questions []domain.MasterQuestion
	for rows.Next() {
		var r domain.MasterQuestion
		err := rows.Scan(&r.Id, &r.Root, &r.Sub, &r.Category, &r.Code, &r.Question)

		if err != nil {
			return nil, err
		}
		questions = append(questions, r)
	}
	return questions, nil
}
