package ai

type WordResult struct {
	Word     string   `json:"word"`
	Meaning  string   `json:"meaning"`
	Examples []string `json:"examples"`
}

type Provider interface {
	QueryWord(word string) (*WordResult, error)
	Name() string
}
