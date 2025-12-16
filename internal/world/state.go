package world

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

const StateFile = "00_SUSTAV/CACHE/world_state.json"

var (
	stateMutex sync.RWMutex
	current   *WorldState
)

// InitWorld učitava stanje
func InitWorld(cfg *config.Config) error {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	os.MkdirAll(filepath.Dir(StateFile), 0755)

	if data, err := os.ReadFile(StateFile); err == nil {
		var loaded WorldState
		if err := json.Unmarshal(data, &loaded); err == nil {
			current = &loaded
			checkDayReset(cfg.Energy.DailyBudget)
			return nil
		}
	}

	current = &WorldState{
		Agents: make(map[string]*AgentRuntime),
	}
	current.Energy.MaxAP = cfg.Energy.DailyBudget
	current.Energy.CurrentAP = cfg.Energy.DailyBudget
	current.Energy.LastReset = time.Now()
	current.GlobalStats.DayCounter = 1

	return saveState()
}

func GetState() WorldState {
	stateMutex.RLock()
	defer stateMutex.RUnlock()
	if current == nil {
		return WorldState{}
	}
	return *current
}

func SpendEnergy(actionType string) bool {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	cost := 0
	switch actionType {
	case "THINK": cost = CostThink
	case "READ": cost = CostRead
	case "WRITE": cost = CostWrite
	case "SEARCH": cost = CostSearch
	case "HIRE": cost = CostHire
	case "IMPROVE": cost = CostSelfImprov
	default: cost = 1
	}

	if current.Energy.CurrentAP >= cost {
		current.Energy.CurrentAP -= cost
		current.GlobalStats.TotalAPSpent += cost
		saveState()
		return true
	}

	style.SystemLog("ENERGY", fmt.Sprintf("Nema energije za %s (%d/%d)", actionType, cost, current.Energy.CurrentAP))
	return false
}

func UpdateAgentStatus(name, role, status, goal string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	if current.Agents == nil {
		current.Agents = make(map[string]*AgentRuntime)
	}

	current.Agents[name] = &AgentRuntime{
		Name:        name,
		Role:        role,
		Status:      status,
		CurrentGoal: goal,
		LastAction:  time.Now(),
	}
}

func checkDayReset(dailyBudget int) {
	now := time.Now()
	last := current.Energy.LastReset
	if now.Day() != last.Day() || time.Since(last) > 24*time.Hour {
		style.SystemLog("ENERGY", ">>> NOVI DAN: ENERGIJA OBNOVLJENA <<<")
		current.Energy.CurrentAP = dailyBudget
		current.Energy.MaxAP = dailyBudget
		current.Energy.LastReset = now
		current.GlobalStats.DayCounter++
		saveState()
	}
}

func saveState() error {
	data, err := json.MarshalIndent(current, "", "  ")
	if err != nil { return err }
	return os.WriteFile(StateFile, data, 0644)
}
