package domain

import (
	"context"
)

type MasterQuestion struct {
	Id       int16  `column:"id"`
	Root     string `column:"root"`
	Sub      string `column:"sub"`
	Category string `column:"category"`
	Code     string `column:"code"`
	Question string `column:"question"`
}

type ViewQuestion struct {
	Code     string `json:"code"`
	Question string `json:"question"`
}

type ViewCategory struct {
	CategoryName string         `json:"category_name"`
	Questions    []ViewQuestion `json:"list_question"`
}

type ViewSubGroup struct {
	SubName    string         `json:"sub_name"`
	Categories []ViewCategory `json:"list_category"`
}

type ViewRootGroup struct {
	RootName string         `json:"root_name"`
	Subs     []ViewSubGroup `json:"list_sub"`
}

type MasterSurveyInterface interface {
	GetQuestions() []MasterQuestion
}

type IQuestionUsecase interface {
	// GelAll(ctx context.Context) ([]MasterQuestion, error)
	GelAllQuestion(ctx context.Context) ([]*MasterQuestion, error)
	GetQuestionById(ctx context.Context, id int) (MasterQuestion, error)

	CreateQuestion(ctx context.Context, question *MasterQuestion) error
	CreateBulkQuestion(ctx context.Context, questions []*MasterQuestion) error
}

type IQuestionRepository interface {
	GetAllQuestion(ctx context.Context) ([]*MasterQuestion, error)
	GetAllQuestionRaw(ctx context.Context) ([]MasterQuestion, error)
	// GetQuestionById(ctx context.Context, id int) (MasterQuestion, error)
	// CreateQuestion(ctx context.Context, question MasterQuestion) (MasterQuestion, error)
	// GetQuestionByRootName(ctx context.Context, rootname string) (MasterQuestion, error)
	// GetQuestionBySubName(ctx context.Context, subname string) (MasterQuestion, error)
	// GetQuestionByCategory(ctx context.Context, categoryname string) (MasterQuestion, error)
	// GetQuestionByCode(ctx context.Context, code string) (MasterQuestion, error)
}

func GetDefaultQuestions() []MasterQuestion {
	return []MasterQuestion{
		{
			Root:     "Survey Ekonomi",
			Sub:      "survey pertanian",
			Category: "pertanian Bahan Pokok",
			Code:     "01",
			Question: "Berapa total produksi beras bulan ini?",
		},
		{
			Root:     "Survey Ekonomi",
			Sub:      "survey pertanian",
			Category: "pertanian Bahan Pokok",
			Code:     "02",
			Question: "Apakah ada kendala distribusi pupuk?",
		},

		// Contoh 2: Kelompok Tani - Bahan Pendukung
		{
			Root:     "Survey Ekonomi",
			Sub:      "survey pertanian",
			Category: "pertanian Bahan Pendukung",
			Code:     "01",
			Question: "Berapa biaya operasional untuk pestisida?",
		},
	}
}
func GetDefaultQuestionRaw() []MasterQuestion {
	return []MasterQuestion{
		{
			Root:     "Survey Ekonomi",
			Sub:      "survey pertanian",
			Category: "pertanian Bahan Pokok",
			Code:     "01",
			Question: "Berapa total produksi beras bulan ini?",
		},
		{
			Root:     "Survey Ekonomi",
			Sub:      "survey pertanian",
			Category: "pertanian Bahan Pokok",
			Code:     "02",
			Question: "Apakah ada kendala distribusi pupuk?",
		},

		// Contoh 2: Kelompok Tani - Bahan Pendukung
		{
			Root:     "Survey Ekonomi",
			Sub:      "survey pertanian",
			Category: "pertanian Bahan Pendukung",
			Code:     "01",
			Question: "Berapa biaya operasional untuk pestisida?",
		},
	}
}
