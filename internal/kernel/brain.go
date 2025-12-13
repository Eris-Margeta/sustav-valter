package kernel

import (
	"fmt"
	"strings"
	"time" // Vraćamo time jer nam treba za Limiter tuning

	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/providers"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
)

type Brain struct {
	Config   *config.Config
	Provider providers.Provider
	Limiter  *RateLimiter
}

func InitializeBrain() (*Brain, error) {
	style.SystemLog("KERNEL", "Inicijalizacija kognitivne matrice...")

	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	// TUNING: Smanjujemo buffer na 2 sekunde umjesto 15 za bolji UX
	// Ako je RPM 20, interval je 3s. Sa bufferom 2s, ukupno čekanje je 5s između burstova.
	limiter := NewRateLimiter(cfg.AI.RPM)
	limiter.SafetyBuffer = 2 * time.Second 

	var provider providers.Provider

	switch cfg.AI.Provider {
	case "gemini":
		if cfg.AI.Keys.Gemini == "" {
			return nil, fmt.Errorf("GEMINI_API_KEY nije postavljen")
		}
		provider, err = providers.NewGeminiProvider(cfg.AI.Keys.Gemini, cfg.AI.Model)
	case "openrouter":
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

// Think implementira ReAct petlju
func (b *Brain) Think(systemPrompt string, userPrompt string, contextData string) (string, error) {
	currentPrompt := fmt.Sprintf(`
%s

--- KONTEKST TVRTKE (TFS SNAPSHOT) ---
%s
--- KRAJ KONTEKSTA ---

UPIT KORISNIKA: %s
`, systemPrompt, contextData, userPrompt)

	maxIterations := 8
	iteration := 0

	for {
		iteration++
		if iteration > maxIterations {
			return "Prekid: Dosegnut maksimalan broj kognitivnih ciklusa.", nil
		}

		b.Limiter.Wait()
		style.SystemLog("THINK", fmt.Sprintf("Ciklus obrade %d/%d...", iteration, maxIterations))

		response, err := b.Provider.GenerateContent(currentPrompt, nil)
		if err != nil {
			return "", fmt.Errorf("greška u kognitivnoj matrici: %v", err)
		}

		hasFunctionCall := false
		var toolOutputs strings.Builder

		for _, part := range response.Parts {
			if part.FunctionCall != nil {
				hasFunctionCall = true
				fc := part.FunctionCall
				style.SystemLog("ACTION", fmt.Sprintf("Kibernetički nalog: %s", fc.Name))

				// IZVRŠAVANJE
				result, err := b.executeTool(fc)
				
				outputEntry := fmt.Sprintf("\n[SUSTAV: Rezultat alata '%s']\n%s\n", fc.Name, result)
				if err != nil {
					style.SystemLog("ERROR", fmt.Sprintf("%v", err))
					outputEntry = fmt.Sprintf("\n[SUSTAV: GREŠKA alata '%s']\n%v\n", fc.Name, err)
				}
				toolOutputs.WriteString(outputEntry)
			}
		}

		if !hasFunctionCall {
			return response.Text(), nil
		}

		currentPrompt += toolOutputs.String()
		currentPrompt += "\n[INSTRUKCIJA]: Nastavi s operacijom. Ako je zadatak gotov, podnesi izvještaj."
	}
}

// executeTool mapira alate
func (b *Brain) executeTool(fc *providers.FunctionCall) (string, error) {
	switch fc.Name {
	case "write_file":
		path, ok1 := fc.Args["path"].(string)
		content, ok2 := fc.Args["content"].(string)
		if !ok1 || !ok2 { return "", fmt.Errorf("neispravni argumenti za write_file") }
		return tools.WriteFile(path, content)

	case "run_shell_command":
		cmd, ok := fc.Args["command"].(string)
		if !ok { return "", fmt.Errorf("neispravni argumenti za run_shell_command") }
		return tools.RunShellCommand(cmd)

	case "sazovi_kolegij": // --- NOVI HANDLER ---
		tema, ok := fc.Args["tema"].(string)
		if !ok { return "", fmt.Errorf("neispravni argumenti za sazovi_kolegij") }
		// Pozivamo rekurzivni proces
		return b.RunMeeting(tema)

	default:
		return "", fmt.Errorf("nepoznat alat: %s", fc.Name)
	}
}
