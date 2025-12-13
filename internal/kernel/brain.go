package kernel

import (
	"fmt"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/providers"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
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

	// style.SystemLog("CONFIG", fmt.Sprintf("Provider: %s | Model: %s", cfg.AI.Provider, cfg.AI.Model))

	switch cfg.AI.Provider {
	case "gemini":
		if cfg.AI.Keys.Gemini == "" {
			return nil, fmt.Errorf("GEMINI_API_KEY nije postavljen")
		}
		provider, err = providers.NewGeminiProvider(cfg.AI.Keys.Gemini, cfg.AI.Model)
	case "openrouter":
		// Za Fazu 1 fokusirani smo na Gemini jer ima najbolji Tool Use support u besplatnoj razini
		// OpenRouter implementacija slijedi kasnije
		if cfg.AI.Keys.OpenRouter == "" {
			return nil, fmt.Errorf("OPENROUTER_API_KEY nije postavljen")
		}
		provider = providers.NewOpenRouterProvider(cfg.AI.Keys.OpenRouter, cfg.AI.Model)
	default:
		return nil, fmt.Errorf("Nepoznat provider: %s", cfg.AI.Provider)
	}

	if err != nil {
		return nil, fmt.Errorf("Greška pri spajanju na AI: %w", err)
	}

	return &Brain{
		Config:   cfg,
		Provider: provider,
		Limiter:  limiter,
	}, nil
}

// Think implementira ReAct petlju (Reasoning + Acting)
// Valter razmišlja, izvršava alate, gleda rezultat, i tek onda odgovara.
func (b *Brain) Think(systemPrompt string, userPrompt string, contextData string) (string, error) {
	// Izgradnja inicijalnog prompta s kontekstom
	currentPrompt := fmt.Sprintf(`
%s

--- KONTEKST TVRTKE (TFS SNAPSHOT) ---
%s
--- KRAJ KONTEKSTA ---

UPIT KORISNIKA: %s
`, systemPrompt, contextData, userPrompt)

	maxIterations := 8 // Dovoljno za složene operacije (npr. napravi 5 fajlova)
	iteration := 0

	for {
		iteration++
		if iteration > maxIterations {
			return "Prekid: Dosegnut maksimalan broj kognitivnih ciklusa (Loop detected).", nil
		}

		// Poštuj Rate Limiter (Centralna Banka Tokena)
		b.Limiter.Wait()
		style.SystemLog("THINK", fmt.Sprintf("Ciklus obrade %d/%d...", iteration, maxIterations))

		// Poziv Provideru
		response, err := b.Provider.GenerateContent(currentPrompt, nil)
		if err != nil {
			// Ovdje bi išla Retry logika (izbačena radi preglednosti koda, ali bitna za produkciju)
			return "", fmt.Errorf("greška u kognitivnoj matrici: %v", err)
		}

		hasFunctionCall := false
		var toolOutputs strings.Builder

		for _, part := range response.Parts {
			// Ako AI samo priča
			if part.Text != "" {
				// Možemo logirati "razmišljanje naglas" ako želimo
				// style.Typewriter(style.ValterFaint, ">> "+part.Text)
			}

			// Ako AI želi koristiti alat (Ruke)
			if part.FunctionCall != nil {
				hasFunctionCall = true
				fc := part.FunctionCall
				style.SystemLog("ACTION", fmt.Sprintf("Kibernetički nalog: %s", fc.Name))

				// IZVRŠAVANJE
				result, err := b.executeTool(fc)
				
				// Formiramo odgovor za AI
				outputEntry := fmt.Sprintf("\n[SUSTAV: Rezultat alata '%s']\n%s\n", fc.Name, result)
				if err != nil {
					style.SystemLog("ERROR", fmt.Sprintf("%v", err))
					outputEntry = fmt.Sprintf("\n[SUSTAV: GREŠKA alata '%s']\n%v\n", fc.Name, err)
				}
				
				toolOutputs.WriteString(outputEntry)
			}
		}

		// Ako nije bilo poziva alata, znači da je AI završio s poslom i dao konačan odgovor
		if !hasFunctionCall {
			return response.Text(), nil
		}

		// Ako JE bilo alata, njihove rezultate dodajemo u razgovor i vrtimo petlju ponovno
		// Kako bi AI znao što se dogodilo i mogao nastaviti (npr. napisao sam fajl, sad ću ga provjeriti)
		currentPrompt += toolOutputs.String()
		currentPrompt += "\n[INSTRUKCIJA]: Nastavi s operacijom na temelju rezultata. Ako je zadatak gotov, podnesi završni izvještaj."
	}
}

// executeTool mapira ime funkcije iz JSON-a na stvarnu Go funkciju u 'tools' paketu
func (b *Brain) executeTool(fc *providers.FunctionCall) (string, error) {
	switch fc.Name {
	case "write_file":
		path, ok1 := fc.Args["path"].(string)
		content, ok2 := fc.Args["content"].(string)
		if !ok1 || !ok2 {
			return "", fmt.Errorf("neispravni argumenti za write_file")
		}
		return tools.WriteFile(path, content)

	case "run_shell_command":
		cmd, ok := fc.Args["command"].(string)
		if !ok {
			return "", fmt.Errorf("neispravni argumenti za run_shell_command")
		}
		return tools.RunShellCommand(cmd)

	default:
		return "", fmt.Errorf("nepoznat alat: %s", fc.Name)
	}
}
