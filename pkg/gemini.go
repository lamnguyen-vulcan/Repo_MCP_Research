package pkg

import (
	"context"

	"google.golang.org/genai"
)

const (
	GEMINI_API_KEY = "123key"
)

func NewGeminiClient() (*genai.Client, error) {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{APIKey: GEMINI_API_KEY})
	if err != nil {
		return nil, err
	}
	return client, nil
}
