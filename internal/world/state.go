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

const (
	StateFile    = "00_SUSTAV/CACHE/world_state.json"
	LockDuration = 2 * time.Minute 
)

var (
	stateMutex sync.RWMutex
	current    *WorldState
)

// InitWorld učitava stanje i postavlja default vrijednosti
func InitWorld(cfg *config.Config) error {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	os.MkdirAll(filepath.Dir(StateFile), 0755)

	if data, err := os.ReadFile(StateFile); err == nil {
		var loaded WorldState
		if err := json.Unmarshal(data, &loaded); err == nil {
			current = &loaded
			
			if current.Phase == "" { current.Phase = PhasePlanning }
			if current.Locks == nil { current.Locks = make(map[string]FileLock) }
			if current.Agents == nil { current.Agents = make(map[string]*AgentRuntime) }

			checkDayReset(cfg.Energy.DailyBudget)
			return nil
		}
	}

	current = &WorldState{
		Agents: make(map[string]*AgentRuntime),
		Locks:  make(map[string]FileLock),
		Phase:  PhasePlanning, 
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
	if current == nil { return WorldState{} }
	return *current
}

func AddEnergy(amount int) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	if current != nil {
		current.Energy.CurrentAP += amount
		if current.Energy.CurrentAP > current.Energy.MaxAP {
			current.Energy.CurrentAP = current.Energy.MaxAP
		}
		saveState()
		style.SystemLog("DEBUG", fmt.Sprintf("Dodano %d AP. Stanje: %d AP", amount, current.Energy.CurrentAP))
	}
}

// SpendEnergy sada vraća TRUE ako ima energije, ali logira upozorenja za Soft Limit
func SpendEnergy(actionType string) bool {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	cost := 1 // Default
	switch actionType {
	case "THINK": cost = CostThink
	case "APICall": cost = CostAPICall
	case "SEARCH": cost = CostSearch
	case "HIRE": cost = CostHire
	}

	// Hard Limit
	if current.Energy.CurrentAP < cost {
		style.SystemLog("ENERGY", fmt.Sprintf("CRITICAL: Nema energije za %s (%d AP)", actionType, current.Energy.CurrentAP))
		return false
	}

	current.Energy.CurrentAP -= cost
	current.GlobalStats.TotalAPSpent += cost
	
	// Soft Limit Warning
	if current.Energy.CurrentAP < EnergySoftLimit && current.Energy.CurrentAP > EnergyCritical {
		style.SystemLog("ENERGY", fmt.Sprintf("UPOZORENJE: Niska energija (%d AP). Završavajte zadatke.", current.Energy.CurrentAP))
	}

	saveState()
	return true
}

// TryLockFile ... (nepromijenjeno, ali skraćeno za prikaz)
func TryLockFile(path string, agentID string) (bool, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	now := time.Now(); path = filepath.Clean(path)
	if lock, exists := current.Locks[path]; exists {
		if now.After(lock.ExpiresAt) { delete(current.Locks, path) } else if lock.OwnerID != agentID {
			return false, fmt.Sprintf("Zaključao %s", lock.OwnerID)
		} else {
			lock.ExpiresAt = now.Add(LockDuration); current.Locks[path] = lock; saveState(); return true, "Lock produžen"
		}
	}
	current.Locks[path] = FileLock{FilePath: path, OwnerID: agentID, LockedAt: now, ExpiresAt: now.Add(LockDuration)}
	saveState(); return true, "Zaključano"
}

func UnlockFile(path string, agentID string) (bool, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	path = filepath.Clean(path)
	if lock, exists := current.Locks[path]; exists {
		if lock.OwnerID == agentID || agentID == "BRANIMIR" {
			delete(current.Locks, path); saveState(); return true, "Otključano"
		}
		return false, fmt.Sprintf("Nisi vlasnik (Vlasnik: %s)", lock.OwnerID)
	}
	return true, "Nije bilo zaključano"
}

func SetPhase(newPhase string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	if current.Phase != newPhase {
		style.SystemLog("PHASE", fmt.Sprintf("Promjena faze: %s -> %s", current.Phase, newPhase))
		current.Phase = newPhase
		current.Locks = make(map[string]FileLock)
		saveState()
	}
}

// UpdateAgentStatus ažurira status u TUI-ju
func UpdateAgentStatus(name, role, status, goal string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	if current.Agents == nil { current.Agents = make(map[string]*AgentRuntime) }
	
	// Ako agent već postoji, zadrži LastProcessedTime
	var processedTime time.Time
	if existing, ok := current.Agents[name]; ok {
		processedTime = existing.LastProcessedTime
	}

	current.Agents[name] = &AgentRuntime{
		Name: name, Role: role, Status: status, CurrentGoal: goal, 
		LastAction: time.Now(),
		LastProcessedTime: processedTime,
	}
}

// MarkAgentProcessed bilježi da je agent "vidio" trenutno stanje svijeta
func MarkAgentProcessed(roleID string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	if agent, ok := current.Agents[roleID]; ok {
		agent.LastProcessedTime = time.Now()
		saveState()
	}
}

func checkDayReset(dailyBudget int) {
	now := time.Now(); last := current.Energy.LastReset
	if now.Day() != last.Day() || time.Since(last) > 24*time.Hour {
		style.SystemLog("ENERGY", ">>> NOVI DAN: ENERGIJA OBNOVLJENA <<<")
		current.Energy.CurrentAP = dailyBudget; current.Energy.MaxAP = dailyBudget; current.Energy.LastReset = now; current.GlobalStats.DayCounter++
		saveState()
	}
}

func saveState() error {
	data, err := json.MarshalIndent(current, "", "  "); if err != nil { return err }
	return os.WriteFile(StateFile, data, 0644)
}
