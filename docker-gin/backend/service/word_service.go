package service

import (
	"encoding/json"
	"errors"

	"docker-gin/ai"
	"docker-gin/model"
	"docker-gin/repository"
)

type WordService struct {
	wordRepo *repository.WordRepo
	aiSvc    *AIService
}

func NewWordService(wordRepo *repository.WordRepo, aiSvc *AIService) *WordService {
	return &WordService{wordRepo: wordRepo, aiSvc: aiSvc}
}

func (s *WordService) QueryWord(userID uint, word, provider string) (*ai.WordResult, bool, error) {
	saved, err := s.wordRepo.FindByUserAndWord(userID, word)
	if err == nil && saved != nil {
		var examples []string
		json.Unmarshal([]byte(saved.Examples), &examples)
		return &ai.WordResult{
			Word:     saved.Word,
			Meaning:  saved.Meaning,
			Examples: examples,
		}, true, nil
	}

	result, err := s.aiSvc.Query(provider, word)
	if err != nil {
		return nil, false, err
	}
	return result, false, nil
}

func (s *WordService) SaveWord(userID uint, word, meaning string, examples []string, aiProvider string) (*model.Word, error) {
	if word == "" || meaning == "" {
		return nil, errors.New("word and meaning required")
	}

	examplesJSON, err := json.Marshal(examples)
	if err != nil {
		return nil, err
	}

	w := &model.Word{
		UserID:     userID,
		Word:       word,
		Meaning:    meaning,
		Examples:   string(examplesJSON),
		AIProvider: aiProvider,
	}
	if err := s.wordRepo.Create(w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *WordService) ListWords(userID uint, page, pageSize int) ([]model.Word, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	return s.wordRepo.FindByUserID(userID, page, pageSize)
}

func (s *WordService) DeleteWord(id, userID uint) error {
	return s.wordRepo.SoftDelete(id, userID)
}
