package kernel

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/genesis"
	"github.com/Eris-Margeta/sustav-valter/internal/providers"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
)

// Brain predstavlja kognitivnu jedinicu sustava
type Brain struct {
	Config   *config.Config
	Provider providers.Provider
	Limiter  *RateLimiter
}

// BrainState služi za pamćenje dokle smo došli (Checkpoint)
type BrainState struct {
	ActiveRequest string    `json:"active_request"` // Originalni upit korisnika
	History       string    `json:"history"`        // Akumulirani prompt (misli + rezultati alata)
	Iteration     int       `json:"iteration"`      // Trenutni korak
	AgentID       string    `json:"agent_id"`       // Tko razmišlja?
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
	limiter.SafetyBuffer = 1 * time.Second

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
// AŽURIRANO (v3.2): Dodan parametar agentID za potrebe zaključavanja datoteka
func (b *Brain) Think(agentID string, systemPrompt string, userPrompt string, contextData string) (string, error) {
	state, err := b.loadState()
	var currentPrompt string
	var startIteration int

	// Provjera: Nastavljamo li isti proces istog agenta?
	if err == nil && state.ActiveRequest == userPrompt && state.AgentID == agentID && time.Since(state.LastUpdate) < 30*time.Minute {
		style.SystemLog("MEMORY", fmt.Sprintf("Nastavljam prethodni proces agenta %s (Korak %d)", agentID, state.Iteration))
		currentPrompt = state.History
		startIteration = state.Iteration
	} else {
		currentPrompt = fmt.Sprintf(`
%s

--- KONTEKST TVRTKE (FILE SYSTEM) ---
%s
--- KRAJ KONTEKSTA ---

UPIT KORISNIKA: %s
`, systemPrompt, contextData, userPrompt)
		startIteration = 0
	}

	maxIterations := 25
	iteration := startIteration

	for {
		iteration++
		if iteration > maxIterations {
			b.clearState()
			return "Prekid: Dosegnut maksimalan broj kognitivnih ciklusa.", nil
		}

		// 1. NAPLATA RAZMIŠLJANJA
		if !world.SpendEnergy("THINK") {
			return "Prekid: Nestalo energije usred misli.", nil
		}

		b.Limiter.Wait()
		style.SystemLog("THINK", fmt.Sprintf("[%s] Ciklus obrade %d/%d...", agentID, iteration, maxIterations))

		b.saveState(agentID, userPrompt, currentPrompt, iteration)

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
				style.SystemLog("ACTION", fmt.Sprintf("[%s] Nalog: %s", agentID, fc.Name))

				// 2. NAPLATA ALATA
				actionType := "ACTION"
				if fc.Name == "google_search" {
					actionType = "SEARCH"
				}
				if fc.Name == "write_file" {
					actionType = "WRITE"
				}
				if fc.Name == "hire_agent" {
					actionType = "HIRE"
				}

				if !world.SpendEnergy(actionType) {
					return fmt.Sprintf("Prekid: Nema dovoljno energije za alat %s.", fc.Name), nil
				}

				// Izvršavanje alata (sada šaljemo agentID za locking)
				result, err := b.executeTool(fc, agentID)

				outputEntry := fmt.Sprintf("\n[SUSTAV: Rezultat alata '%s']\n%s\n", fc.Name, result)
				if err != nil {
					style.SystemLog("ERROR", fmt.Sprintf("%v", err))
					outputEntry = fmt.Sprintf("\n[SUSTAV: GREŠKA alata '%s']\n%v\n", fc.Name, err)
				}

				toolOutputs.WriteString(outputEntry)
			}
		}

		if !hasFunctionCall {
			b.clearState()
			return response.Text(), nil
		}

		currentPrompt += toolOutputs.String()
		currentPrompt += "\n[INSTRUKCIJA]: Analiziraj rezultat alata. Ako imaš dovoljno informacija, napiši konačan odgovor. Ako ne, pozovi sljedeći alat."

		b.saveState(agentID, userPrompt, currentPrompt, iteration)
	}
}

// Helperi za State Management
func (b *Brain) saveState(agentID, request, history string, iter int) {
	state := BrainState{
		ActiveRequest: request,
		History:       history,
		Iteration:     iter,
		AgentID:       agentID,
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

func (b *Brain) executeTool(fc *providers.FunctionCall, agentID string) (string, error) {
	switch fc.Name {
	case "write_file":
		path, ok1 := fc.Args["path"].(string)
		content, ok2 := fc.Args["content"].(string)
		if !ok1 || !ok2 {
			return "", fmt.Errorf("neispravni argumenti za write_file")
		}
		// Prije pisanja, provjeri lock!
		isLocked, msg := world.TryLockFile(path, agentID)
		if !isLocked {
			return fmt.Sprintf("ZABRANJENO: Datoteka je zaključana (%s). Pričekaj da se oslobodi.", msg), nil
		}
		return tools.WriteFile(path, content)

	case "read_file":
		path, ok := fc.Args["path"].(string)
		if !ok {
			return "", fmt.Errorf("neispravni argumenti za read_file")
		}
		return tools.ReadFile(path)

	case "move_file":
		src, ok1 := fc.Args["source_path"].(string)
		dst, ok2 := fc.Args["dest_path"].(string)
		if !ok1 || !ok2 {
			return "", fmt.Errorf("neispravni argumenti za move_file")
		}
		return tools.MoveFile(src, dst)

	// NOVI ALATI ZA LOCKING (V3.2)
	case "lock_file":
		path, ok := fc.Args["path"].(string)
		if !ok {
			return "", fmt.Errorf("path obavezan")
		}
		success, msg := world.TryLockFile(path, agentID)
		if success {
			return fmt.Sprintf("USPJEH: Datoteka '%s' je sada zaključana na tebe. Imaš 2 minute.", path), nil
		}
		return fmt.Sprintf("GREŠKA: Ne mogu zaključati. %s", msg), nil

	case "unlock_file":
		path, ok := fc.Args["path"].(string)
		if !ok {
			return "", fmt.Errorf("path obavezan")
		}
		success, msg := world.UnlockFile(path, agentID)
		if success {
			return fmt.Sprintf("USPJEH: Datoteka '%s' je otključana.", path), nil
		}
		return fmt.Sprintf("GREŠKA: %s", msg), nil

	case "run_shell_command":
		cmd, ok := fc.Args["command"].(string)
		if !ok {
			return "", fmt.Errorf("neispravni argumenti za run_shell_command")
		}
		return tools.RunShellCommand(cmd)

	case "sazovi_kolegij":
		tema, ok := fc.Args["tema"].(string)
		if !ok {
			return "", fmt.Errorf("neispravni argumenti za sazovi_kolegij")
		}
		return b.RunMeeting(tema)

	case "hire_agent":
		roleID, ok := fc.Args["role_id"].(string)
		if !ok {
			return "", fmt.Errorf("neispravni argumenti za hire_agent")
		}

		if err := genesis.HireAgent(roleID); err != nil {
			return fmt.Sprintf("GREŠKA PRI ZAPOŠLJAVANJU: %v", err), nil
		}
		return fmt.Sprintf("USPJEH: Agent '%s' je zaposlen. Kreirana je njegova struktura i dosje.", roleID), nil

	case "google_search":
		query, ok := fc.Args["query"].(string)
		if !ok {
			return "", fmt.Errorf("neispravni argumenti za google_search")
		}

		return tools.PerformGoogleSearch(
			query,
			b.Config.AI.Keys.GoogleSearchKey,
			b.Config.AI.Keys.GoogleSearchCX,
		)
	default:
		return "", fmt.Errorf("nepoznat alat: %s", fc.Name)
	}
}
