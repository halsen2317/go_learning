package service

import (
	"docker-gin/ai"
	"docker-gin/config"
)

type AIService struct {
	providers map[string]ai.Provider
}

func NewAIService(cfg *config.Config) *AIService {
	return &AIService{
		providers: map[string]ai.Provider{
			"deepseek": ai.NewOpenAIProvider("deepseek", cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL, cfg.DeepSeekModel),
			"qwen":     ai.NewOpenAIProvider("qwen", cfg.QwenAPIKey, cfg.QwenBaseURL, cfg.QwenModel),
		},
	}
}

func (s *AIService) Query(providerName, word string) (*ai.WordResult, error) {
	p, ok := s.providers[providerName]
	if !ok {
		p = s.providers["deepseek"]
	}
	return p.QueryWord(word)
}
