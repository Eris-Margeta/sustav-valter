package kernel

import (
	"fmt"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/providers"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// Brain predstavlja kognitivnu jedinicu sustava
type Brain struct {
	Config   *config.Config
	Provider providers.Provider
}

// InitializeBrain uspostavlja neuralnu vezu
func InitializeBrain() (*Brain, error) {
	style.SystemLog("KERNEL", "Inicijalizacija kognitivne matrice...")

	// 1. Učitaj Config
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	// 2. Odaberi Providera (Defaultamo na Gemini jer je u zshrc)
	// Ovdje hardcodiramo logiku da preferira Gemini za Valtera
	var provider providers.Provider
	
	if cfg.APIKeys.Gemini != "" {
		style.SystemLog("UPLINK", "Spajanje na Gemini-Pro čvor...")
		provider, err = providers.NewGeminiProvider(cfg.APIKeys.Gemini, "gemini-2.0-flash")
	} else if cfg.APIKeys.OpenRouter != "" {
		style.SystemLog("UPLINK", "Spajanje na OpenRouter čvor...")
		provider = providers.NewOpenRouterProvider(cfg.APIKeys.OpenRouter, "google/gemini-2.0-flash-001")
	} else {
		return nil, fmt.Errorf("Nema dostupnih API ključeva. Sustav je slijep.")
	}

	if err != nil {
		return nil, fmt.Errorf("Greška pri spajanju na AI providera: %w", err)
	}

	style.SystemLog("KERNEL", "Kognitivna matrica stabilna.")
	
	return &Brain{
		Config:   cfg,
		Provider: provider,
	}, nil
}

// Think šalje misao u oblak i vraća odgovor
func (b *Brain) Think(systemPrompt string, userPrompt string, contextData string) (string, error) {
	// Izgradnja punog prompta
	fullPrompt := fmt.Sprintf(`
%s

--- KONTEKST TVRTKE (TFS SNAPSHOT) ---
%s
--- KRAJ KONTEKSTA ---

UPIT KORISNIKA: %s
`, systemPrompt, contextData, userPrompt)

	start := time.Now()
	style.SystemLog("THINK", "Obrađujem podatke...")
	
	// Za sada šaljemo nil za tools, to dodajemo kasnije
	response, err := b.Provider.GenerateContent(fullPrompt, nil)
	if err != nil {
		return "", err
	}

	duration := time.Since(start)
	style.SystemLog("THINK", fmt.Sprintf("Odgovor generiran u %s", duration))

	return response.Text(), nil
}
