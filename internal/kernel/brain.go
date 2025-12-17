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

	// Inicijalizacija PM sustava (ako već nije)
	world.InitPM()

	return &Brain{
		Config:   cfg,
		Provider: provider,
		Limiter:  limiter,
	}, nil
}

// Think implementira ReAct petlju (Reasoning + Acting)
func (b *Brain) Think(agentID string, systemPrompt string, userPrompt string, contextData string) (string, error) {
	// NAPOMENA: Naplata energije (1 AP) je sada u Provideru (gemini.go).
	// Ovdje ne skidamo energiju da izbjegnemo duplo naplaćivanje.

	state, err := b.loadState()
	var currentPrompt string
	var startIteration int

	// Učitavamo PM Board da agent vidi stanje projekata
	pmBoardSummary, _ := world.GetBoardSummary()

	if err == nil && state.ActiveRequest == userPrompt && state.AgentID == agentID && time.Since(state.LastUpdate) < 30*time.Minute {
		style.SystemLog("MEMORY", fmt.Sprintf("Nastavljam prethodni proces agenta %s (Korak %d)", agentID, state.Iteration))
		currentPrompt = state.History
		startIteration = state.Iteration
	} else {
		// Ubacujemo PM Board u kontekst
		currentPrompt = fmt.Sprintf(`
%s

--- KONTEKST TVRTKE (FILE SYSTEM) ---
%s
--- PROJECT MANAGEMENT BOARD (ZADACI) ---
%s
(NAPOMENA: Prije kreiranja novog zadatka, provjeri ovu ploču da izbjegneš duplikate!)
--- KRAJ KONTEKSTA ---

UPIT KORISNIKA: %s
`, systemPrompt, contextData, pmBoardSummary, userPrompt)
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

		b.Limiter.Wait()
		style.SystemLog("THINK", fmt.Sprintf("[%s] Ciklus obrade %d/%d...", agentID, iteration, maxIterations))
		b.saveState(agentID, userPrompt, currentPrompt, iteration)

		// Ovdje se događa HTTP request -> Provider skida 1 AP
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

				// Specifični alati i dalje imaju dodatnu cijenu
				actionType := "ACTION"
				if fc.Name == "google_search" { actionType = "SEARCH" }
				if fc.Name == "hire_agent" { actionType = "HIRE" }

				if actionType != "ACTION" {
					if !world.SpendEnergy(actionType) {
						return fmt.Sprintf("Prekid: Nema dovoljno energije za alat %s.", fc.Name), nil
					}
				}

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
		
		// Osvježavamo PM Board u promptu nakon alata (možda je promijenjen)
		newBoardSummary, _ := world.GetBoardSummary()
		if newBoardSummary != pmBoardSummary {
			currentPrompt += fmt.Sprintf("\n[AŽURIRANJE SUSTAVA: Stanje PM ploče se promijenilo]\n%s\n", newBoardSummary)
			pmBoardSummary = newBoardSummary
		}

		currentPrompt += "\n[INSTRUKCIJA]: Analiziraj rezultat alata. Ako imaš dovoljno informacija, napiši konačan odgovor. Ako ne, pozovi sljedeći alat."
		b.saveState(agentID, userPrompt, currentPrompt, iteration)
	}
}

// Helperi za State Management
func (b *Brain) saveState(agentID, request, history string, iter int) {
	state := BrainState{
		ActiveRequest: request, History: history, Iteration: iter, AgentID: agentID, LastUpdate: time.Now(),
	}
	data, _ := json.MarshalIndent(state, "", "  ")
	_ = os.WriteFile(BrainStateFile, data, 0644)
}

func (b *Brain) loadState() (*BrainState, error) {
	data, err := os.ReadFile(BrainStateFile)
	if err != nil { return nil, err }
	var state BrainState
	if err := json.Unmarshal(data, &state); err != nil { return nil, err }
	return &state, nil
}

func (b *Brain) clearState() {
	_ = os.Remove(BrainStateFile)
}

// executeTool prebacuje poziv na tool registry
// Napomena: Proširit ćemo ovo u Fazi 2 s novim PM alatima
func (b *Brain) executeTool(fc *providers.FunctionCall, agentID string) (string, error) {
	// Prvo provjeri standardne alate u tools/tools.go
	// Zatim nove PM alate u tools/pm_tools.go (koji ćemo kreirati)
	
	// Za sada koristimo postojeći switch, u idućem koraku ćemo ga refaktorirati da podrži PM alate
	switch fc.Name {
	case "write_file":
		path, _ := fc.Args["path"].(string)
		content, _ := fc.Args["content"].(string)
		isLocked, msg := world.TryLockFile(path, agentID)
		if !isLocked { return fmt.Sprintf("ZABRANJENO: Datoteka je zaključana (%s).", msg), nil }
		return tools.WriteFile(path, content)

	case "read_file":
		path, _ := fc.Args["path"].(string)
		return tools.ReadFile(path)

	case "move_file":
		src, _ := fc.Args["source_path"].(string)
		dst, _ := fc.Args["dest_path"].(string)
		return tools.MoveFile(src, dst)

	case "lock_file":
		path, _ := fc.Args["path"].(string)
		success, msg := world.TryLockFile(path, agentID)
		if success { return fmt.Sprintf("USPJEH: Datoteka '%s' je zaključana.", path), nil }
		return fmt.Sprintf("GREŠKA: %s", msg), nil

	case "unlock_file":
		path, _ := fc.Args["path"].(string)
		success, msg := world.UnlockFile(path, agentID)
		if success { return fmt.Sprintf("USPJEH: Datoteka '%s' je otključana.", path), nil }
		return fmt.Sprintf("GREŠKA: %s", msg), nil

	case "run_shell_command":
		cmd, _ := fc.Args["command"].(string)
		return tools.RunShellCommand(cmd)

	case "hire_agent":
		roleID, _ := fc.Args["role_id"].(string)
		if err := genesis.HireAgent(roleID); err != nil {
			return fmt.Sprintf("GREŠKA: %v", err), nil
		}
		return fmt.Sprintf("USPJEH: Agent '%s' je zaposlen.", roleID), nil
	
	case "delegate_task":
		assignee, _ := fc.Args["assignee_id"].(string)
		title, _ := fc.Args["task_title"].(string)
		desc, _ := fc.Args["task_description"].(string)
		sector, _ := fc.Args["sector_path"].(string)
		return tools.DelegateTask(assignee, title, desc, sector)

	case "update_psychology":
		field, _ := fc.Args["field_path"].(string)
		value, _ := fc.Args["new_value"].(string)
		return tools.UpdatePsychology(agentID, field, value)

	case "google_search":
		query, _ := fc.Args["query"].(string)
		return tools.PerformGoogleSearch(query, b.Config.AI.Keys.GoogleSearchKey, b.Config.AI.Keys.GoogleSearchCX)
	
	// --- NOVI PM ALATI (Placeholder - implementacija u Fazi 2) ---
	case "pm_create_project", "pm_create_task", "pm_update_status":
		return tools.ExecutePMTool(fc.Name, fc.Args, agentID) 

	default:
		return "", fmt.Errorf("nepoznat alat: %s", fc.Name)
	}
}
