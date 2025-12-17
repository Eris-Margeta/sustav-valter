package providers

import (
	"context"
	"fmt"
	"log"

	"github.com/Eris-Margeta/sustav-valter/internal/tools" 
	"github.com/Eris-Margeta/sustav-valter/internal/world"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiProvider struct {
	client    *genai.GenerativeModel
	modelName string
	ctx       context.Context
	// Dodajemo Tools polje da bude dostupno Brain-u ako ga želi mijenjati
	Tools     []*genai.Tool
}

func NewGeminiProvider(apiKey, modelName string) (Provider, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("greška pri kreiranju Gemini klijenta: %w", err)
	}

	model := client.GenerativeModel(modelName)
	model.SetTemperature(0.0) // Hladna, birokratska preciznost

	// Učitavamo alate iz registra (uključujući Google Search)
	// Ovo je ključno - model mora znati za alate PRIJE starta chata.
	geminiTools := tools.GetGeminiTools()
	model.Tools = geminiTools

	// Podesi sigurnosne postavke da nas ne blokira previše
	model.SafetySettings = []*genai.SafetySetting{
		{
			Category:  genai.HarmCategoryHarassment,
			Threshold: genai.HarmBlockOnlyHigh,
		},
		{
			Category:  genai.HarmCategoryDangerousContent,
			Threshold: genai.HarmBlockOnlyHigh,
		},
	}

	return &GeminiProvider{
		client:    model,
		modelName: modelName,
		ctx:       ctx,
		Tools:     geminiTools,
	}, nil
}

func (p *GeminiProvider) GenerateContent(prompt string, toolsConfig any) (*GenerateContentResponse, error) {
	// --- ATOMIC ENERGY CHARGE (v4.5.7) ---
	// Naplata se vrši neposredno prije slanja zahtjeva.
	// Ovo garantira da se energija troši samo na stvarne API pozive.
	if !world.SpendEnergy("APICall") {
		return nil, fmt.Errorf("CRITICAL: Nedovoljno energije (0 AP) za komunikaciju s neuralnom mrežom")
	}

	// StartChat nasljeđuje alate postavljene na modelu (p.client.Tools)
	cs := p.client.StartChat()

	// Ako imamo specifičan config alata (npr. želimo forsirati search), možemo ga ovdje primijeniti
	// Ali za sada vjerujemo modelu da će sam odabrati alat iz p.client.Tools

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
			default:
				// Google Search Grounding ponekad ne vraća eksplicitni FunctionCall
				// nego samo tekst s metapodacima. 
				// Ako dobijemo nešto nepoznato, logiramo radi debugiranja.
				log.Printf("[GEMINI PROVIDER] Nepoznat tip odgovora: %T", v)
			}
			ourResponse.Parts = append(ourResponse.Parts, ourPart)
		}
	}
	
	return ourResponse, nil
}
