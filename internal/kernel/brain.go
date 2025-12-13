package kernel

import (
	"fmt"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/providers"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// Brain predstavlja kognitivnu jedinicu sustava
type Brain struct {
	Config   *config.Config
	Provider providers.Provider
	Limiter  *RateLimiter
}

// InitializeBrain uspostavlja neuralnu vezu
func InitializeBrain() (*Brain, error) {
	style.SystemLog("KERNEL", "Inicijalizacija kognitivne matrice...")

	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	limiter := NewRateLimiter(cfg.AI.RPM)

	var provider providers.Provider

	style.SystemLog("CONFIG", fmt.Sprintf("Provider: %s | Model: %s", cfg.AI.Provider, cfg.AI.Model))

	switch cfg.AI.Provider {
	case "gemini":
		if cfg.AI.Keys.Gemini == "" {
			return nil, fmt.Errorf("GEMINI_API_KEY nije postavljen")
		}
		style.SystemLog("UPLINK", "Spajanje na Google Gemini...")
		provider, err = providers.NewGeminiProvider(cfg.AI.Keys.Gemini, cfg.AI.Model)

	case "openrouter":
		if cfg.AI.Keys.OpenRouter == "" {
			return nil, fmt.Errorf("OPENROUTER_API_KEY nije postavljen")
		}
		style.SystemLog("UPLINK", "Spajanje na OpenRouter...")
		provider = providers.NewOpenRouterProvider(cfg.AI.Keys.OpenRouter, cfg.AI.Model)

	default:
		return nil, fmt.Errorf("Nepoznat provider: %s", cfg.AI.Provider)
	}

	if err != nil {
		return nil, fmt.Errorf("Greška pri spajanju na AI: %w", err)
	}

	style.SystemLog("KERNEL", "Kognitivna matrica stabilna.")

	return &Brain{
		Config:   cfg,
		Provider: provider,
		Limiter:  limiter,
	}, nil
}

// Think šalje misao u oblak s ugrađenim Retry mehanizmom
func (b *Brain) Think(systemPrompt string, userPrompt string, contextData string) (string, error) {
	fullPrompt := fmt.Sprintf(`
%s

--- KONTEKST TVRTKE (TFS SNAPSHOT) ---
%s
--- KRAJ KONTEKSTA ---

UPIT KORISNIKA: %s
`, systemPrompt, contextData, userPrompt)

	maxRetries := 3
	baseWait := time.Second * 10

	for i := 0; i < maxRetries; i++ {
		// 1. Poštuj naš lokalni Rate Limiter
		b.Limiter.Wait()

		start := time.Now()
		style.SystemLog("THINK", fmt.Sprintf("Šaljem upit (Pokušaj %d/%d)...", i+1, maxRetries))

		response, err := b.Provider.GenerateContent(fullPrompt, nil)
		
		if err == nil {
			// Uspjeh!
			duration := time.Since(start)
			style.SystemLog("THINK", fmt.Sprintf("Odgovor primljen u %s", duration))
			return response.Text(), nil
		}

		// 2. Analiza greške
		if strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "Quota exceeded") {
			style.Typewriter(style.ValterYellow, fmt.Sprintf(">> UPOZORENJE: Centralni komitet je preopterećen (429)."))
			
			// Eksponencijalno čekanje (10s, 20s, 40s...)
			wait := baseWait * time.Duration(i+1)
			style.SystemLog("WAIT", fmt.Sprintf("Hlađenje sustava: %v...", wait))
			time.Sleep(wait)
			continue
		}

		// Ako nije 429, vrati pravu grešku
		return "", err
	}

	return "", fmt.Errorf("Sustav nije uspio uspostaviti vezu nakon %d pokušaja.", maxRetries)
}
