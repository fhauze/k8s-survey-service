package usecase

import (
	"api-survey/internal/domain"
	"api-survey/logger"
	"context"
	"log/slog"
)

type QuestionUsecase struct {
	repos domain.IQuestionRepository
}

func NewQuestionUsecase(questionRepo domain.IQuestionRepository) *QuestionUsecase {
	return &QuestionUsecase{repos: questionRepo}
}

func (qc *QuestionUsecase) GetAllQuestion(ctx context.Context) ([]*domain.MasterQuestion, error) {
	questions, err := qc.repos.GetAllQuestion(ctx)
	if err != nil || len(questions) == 0 {
		// file, _ := os.OpenFile("Logger.log", os.O_CREATE|os.O_APPEND, 0666)
		// defer file.Close()
		// fileLogger := log.New(file, "CUSTOM: ", log.Ldate|log.Ltime|log.Lshortfile)
		// fileLogger.Println("Log dari survey usecase => ", err)
		slog.ErrorContext(ctx, "Gagal mengambil kuesioner dari database",
			"error", err.Error(),
			"layer", "usecase",
		)
		logger.DD(err, questions)
		return questions, nil
	}
	return questions, nil
}

func (qc *QuestionUsecase) GetAllQuestionRaw(ctx context.Context) ([]domain.MasterQuestion, error) {
	questions, err := qc.repos.GetAllQuestionRaw(ctx)
	if err != nil || len(questions) == 0 {
		// file, _ := os.OpenFile("Logger.log", os.O_CREATE|os.O_APPEND, 0666)
		// defer file.Close()
		// fileLogger := log.New(file, "CUSTOM: ", log.Ldate|log.Ltime|log.Lshortfile)
		// fileLogger.Println("Log dari survey usecase => ", err)
		slog.ErrorContext(ctx, "Gagal mengambil kuesioner dari database",
			"error", err.Error(),
			"layer", "usecase",
		)
		logger.DD(err, questions)
		return questions, nil
	}
	return questions, nil
}
