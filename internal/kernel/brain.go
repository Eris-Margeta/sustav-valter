package kernel

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
 "github.com/Eris-Margeta/sustav-valter/internal/genesis" 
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

// BrainState služi za pamćenje dokle smo došli (Checkpoint)
type BrainState struct {
	ActiveRequest string   `json:"active_request"` // Originalni upit korisnika
	History       string   `json:"history"`        // Akumulirani prompt (misli + rezultati alata)
	Iteration     int      `json:"iteration"`      // Trenutni korak
	LastUpdate    time.Time `json:"last_update"`
}

const BrainStateFile = "00_SUSTAV/CACHE/brain_state.json"

// InitializeBrain uspostavlja neuralnu vezu
func InitializeBrain() (*Brain, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	limiter := NewRateLimiter(cfg.AI.RPM)
	limiter.SafetyBuffer = 2 * time.Second

	var provider providers.Provider

	switch cfg.AI.Provider {
	case "gemini":
		if cfg.AI.Keys.Gemini == "" {
			return nil, fmt.Errorf("GEMINI_API_KEY nije postavljen")
		}
		provider, err = providers.NewGeminiProvider(cfg.AI.Keys.Gemini, cfg.AI.Model)
		if err != nil {
			return nil, fmt.Errorf("Greška pri inicijalizaciji Gemini providera: %w", err)
		}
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

// Think implementira ReAct petlju (Reasoning + Acting)
func (b *Brain) Think(systemPrompt string, userPrompt string, contextData string) (string, error) {
	// 1. PROVJERA POSTOJEĆEG STANJA (Resume capability)
	state, err := b.loadState()
	var currentPrompt string
	var startIteration int

	// Ako imamo spremljeno stanje i ono je za ISTI upit i nije staro (npr. < 30 min)
	if err == nil && state.ActiveRequest == userPrompt && time.Since(state.LastUpdate) < 30*time.Minute {
		style.SystemLog("MEMORY", fmt.Sprintf("Nastavljam prethodni proces (Korak %d)", state.Iteration))
		currentPrompt = state.History
		startIteration = state.Iteration
	} else {
		// Inače krećemo ispočetka
		currentPrompt = fmt.Sprintf(`
%s

--- KONTEKST TVRTKE (FILE SYSTEM) ---
%s
--- KRAJ KONTEKSTA ---

UPIT KORISNIKA: %s
`, systemPrompt, contextData, userPrompt)
		startIteration = 0
	}

	maxIterations := 10 // Povećali smo malo limit za složene zadatke
	iteration := startIteration

	for {
		iteration++
		if iteration > maxIterations {
			b.clearState() // Brišemo stanje da ne zapnemo vječno
			return "Prekid: Dosegnut maksimalan broj kognitivnih ciklusa.", nil
		}

		b.Limiter.Wait()
		style.SystemLog("THINK", fmt.Sprintf("Ciklus obrade %d/%d...", iteration, maxIterations))

		// Zapisujemo trenutno stanje PRIJE poziva AI-a (u slučaju da AI pukne)
		b.saveState(userPrompt, currentPrompt, iteration)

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
			b.clearState() // Gotovo je, brišemo checkpoint
			return response.Text(), nil
		}

		currentPrompt += toolOutputs.String()
		currentPrompt += "\n[INSTRUKCIJA]: Analiziraj rezultat alata. Ako imaš dovoljno informacija, napiši konačan odgovor. Ako ne, pozovi sljedeći alat."
		
		// Spremamo stanje NAKON alata (tako da u idućem krugu znamo rezultate)
		b.saveState(userPrompt, currentPrompt, iteration)
	}
}

// Helperi za State Management
func (b *Brain) saveState(request, history string, iter int) {
	state := BrainState{
		ActiveRequest: request,
		History:       history,
		Iteration:     iter,
		LastUpdate:    time.Now(),
	}
	data, _ := json.MarshalIndent(state, "", "  ")
	_ = os.WriteFile(BrainStateFile, data, 0644)
}

func (b *Brain) loadState() (*BrainState, error) {
	data, err := os.ReadFile(BrainStateFile)
	if err != nil {
		return nil, err
	}
	var state BrainState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

func (b *Brain) clearState() {
	_ = os.Remove(BrainStateFile)
}

// executeTool mapira ime funkcije iz JSON-a na stvarnu Go funkciju
func (b *Brain) executeTool(fc *providers.FunctionCall) (string, error) {
	switch fc.Name {
	case "write_file":
		path, ok1 := fc.Args["path"].(string)
		content, ok2 := fc.Args["content"].(string)
		if !ok1 || !ok2 { return "", fmt.Errorf("neispravni argumenti za write_file") }
		return tools.WriteFile(path, content)

	case "read_file":
		path, ok := fc.Args["path"].(string)
		if !ok { return "", fmt.Errorf("neispravni argumenti za read_file") }
		return tools.ReadFile(path)

	case "run_shell_command":
		cmd, ok := fc.Args["command"].(string)
		if !ok { return "", fmt.Errorf("neispravni argumenti za run_shell_command") }
		return tools.RunShellCommand(cmd)

	case "sazovi_kolegij":
		tema, ok := fc.Args["tema"].(string)
		if !ok { return "", fmt.Errorf("neispravni argumenti za sazovi_kolegij") }
		return b.RunMeeting(tema)
		
	case "hire_agent":
		roleID, ok := fc.Args["role_id"].(string)
		if !ok { return "", fmt.Errorf("neispravni argumenti za hire_agent") }
		
		// Pozivamo hiring logiku
		if err := genesis.HireAgent(roleID); err != nil {
			return fmt.Sprintf("GREŠKA PRI ZAPOŠLJAVANJU: %v", err), nil
		}
		return fmt.Sprintf("USPJEH: Agent '%s' je zaposlen. Kreirana je njegova struktura i dosje.", roleID), nil

	case "google_search":
		query, ok := fc.Args["query"].(string)
		if !ok { return "", fmt.Errorf("neispravni argumenti za google_search") }
		
		// Pozivamo našu novu funkciju s cache-om
		// Koristimo API ključeve iz konfiguracije
		return tools.PerformGoogleSearch(
			query, 
			b.Config.AI.Keys.GoogleSearchKey, 
			b.Config.AI.Keys.GoogleSearchCX,
		)	
	default:

		return "", fmt.Errorf("nepoznat alat: %s", fc.Name)
	}
}
