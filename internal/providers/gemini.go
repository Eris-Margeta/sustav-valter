package providers

import (
	"context"
	"fmt"

	"github.com/Eris-Margeta/sustav-valter/internal/tools" 
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiProvider struct {
	client    *genai.GenerativeModel
	modelName string
	// Dodajemo context i session za chat history (bitno za tool use)
	ctx       context.Context
}

func NewGeminiProvider(apiKey, modelName string) (Provider, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("greška pri kreiranju Gemini klijenta: %w", err)
	}

	model := client.GenerativeModel(modelName)
	model.SetTemperature(0.0) // Hladna, birokratska preciznost

	// KLJUČNO: Ovdje predajemo alate modelu
	model.Tools = tools.GetGeminiTools()

	return &GeminiProvider{
		client:    model,
		modelName: modelName,
		ctx:       ctx,
	}, nil
}

func (p *GeminiProvider) GenerateContent(prompt string, toolsConfig any) (*GenerateContentResponse, error) {
	// Za tool use moramo koristiti ChatSession, inače model nema kontekst
	// da je funkcija izvršena u idućem koraku.
	cs := p.client.StartChat()

	// Šaljemo poruku
	resp, err := cs.SendMessage(p.ctx, genai.Text(prompt))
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
				// Prevodimo Google FunctionCall u našu strukturu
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
