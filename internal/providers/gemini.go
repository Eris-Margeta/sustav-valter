package providers

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiProvider struct {
	client    *genai.GenerativeModel
	modelName string
}

func NewGeminiProvider(apiKey, modelName string) (Provider, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("greška pri kreiranju Gemini klijenta: %w", err)
	}

	model := client.GenerativeModel(modelName)
	model.SetTemperature(0.0) // Želimo preciznost, ne kreativnost

	return &GeminiProvider{
		client:    model,
		modelName: modelName,
	}, nil
}

func (p *GeminiProvider) GenerateContent(prompt string, tools any) (*GenerateContentResponse, error) {
	ctx := context.Background()

	// Ovdje ćemo kasnije dodati alate (tools)
	// p.client.Tools = ...

	resp, err := p.client.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, err
	}

	ourResponse := &GenerateContentResponse{
		Parts: []Part{},
	}

	if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
		for _, part := range resp.Candidates[0].Content.Parts {
			ourPart := Part{}
			switch v := part.(type) {
			case genai.Text:
				ourPart.Text = string(v)
			case genai.FunctionCall:
				ourPart.FunctionCall = &FunctionCall{
					Name: v.Name,
					Args: v.Args,
				}
			}
			ourResponse.Parts = append(ourResponse.Parts, ourPart)
		}
	}
	return ourResponse, nil
}
