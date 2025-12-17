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
	LockDuration = 2 * time.Minute // Koliko dugo agent smije držati fajl prije nego ga sustav nasilno otključa
)

var (
	stateMutex sync.RWMutex
	current    *WorldState
)

// InitWorld učitava stanje i postavlja default vrijednosti za V3.2
func InitWorld(cfg *config.Config) error {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	os.MkdirAll(filepath.Dir(StateFile), 0755)

	if data, err := os.ReadFile(StateFile); err == nil {
		var loaded WorldState
		if err := json.Unmarshal(data, &loaded); err == nil {
			current = &loaded
			
			// Migracija za stare save-ove (V3.1 -> V3.2)
			if current.Phase == "" {
				current.Phase = PhasePlanning
			}
			if current.Locks == nil {
				current.Locks = make(map[string]FileLock)
			}
			if current.Agents == nil {
				current.Agents = make(map[string]*AgentRuntime)
			}

			checkDayReset(cfg.Energy.DailyBudget)
			return nil
		}
	}

	// Novo stanje
	current = &WorldState{
		Agents: make(map[string]*AgentRuntime),
		Locks:  make(map[string]FileLock),
		Phase:  PhasePlanning, // Počinjemo s planiranjem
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

// AddEnergy omogućuje ručno dodavanje energije (Cheat Code za Devove)
func AddEnergy(amount int) {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	if current != nil {
		current.Energy.CurrentAP += amount
		// Ne dozvoljavamo da pređe MaxAP (ili dozvoljavamo za testiranje? Ipak limitiramo.)
		if current.Energy.CurrentAP > current.Energy.MaxAP {
			current.Energy.CurrentAP = current.Energy.MaxAP
		}
		saveState()
		style.SystemLog("DEBUG", fmt.Sprintf("Dodano %d AP. Trenutno stanje: %d AP", amount, current.Energy.CurrentAP))
	}
}

func SpendEnergy(actionType string) bool {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	cost := 0
	switch actionType {
	case "THINK":
		cost = CostThink
	case "APICall":
		cost = CostAPICall
	case "READ":
		cost = CostRead
	case "WRITE":
		cost = CostWrite
	case "SEARCH":
		cost = CostSearch
	case "HIRE":
		cost = CostHire
	case "IMPROVE":
		cost = CostSelfImprov
	default:
		cost = 1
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

// --- FILE LOCKING SUSTAV (V3.2) ---

func TryLockFile(path string, agentID string) (bool, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	now := time.Now()
	path = filepath.Clean(path)

	// Provjera postojećeg locka
	if lock, exists := current.Locks[path]; exists {
		// Ako je lock istekao, brišemo ga i nastavljamo
		if now.After(lock.ExpiresAt) {
			delete(current.Locks, path)
		} else if lock.OwnerID != agentID {
			// Zaključano od strane drugog agenta
			return false, fmt.Sprintf("Zaključao %s (Istječe za %ds)", lock.OwnerID, int(lock.ExpiresAt.Sub(now).Seconds()))
		} else {
			// Već je moj, samo produži vrijeme
			lock.ExpiresAt = now.Add(LockDuration)
			current.Locks[path] = lock
			saveState()
			return true, "Lock produžen"
		}
	}

	// Kreiraj novi lock
	current.Locks[path] = FileLock{
		FilePath:  path,
		OwnerID:   agentID,
		LockedAt:  now,
		ExpiresAt: now.Add(LockDuration),
	}
	saveState()
	return true, "Zaključano"
}

func UnlockFile(path string, agentID string) (bool, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()

	path = filepath.Clean(path)
	
	if lock, exists := current.Locks[path]; exists {
		// Samo vlasnik može otključati (ili admin Branimir)
		if lock.OwnerID == agentID || agentID == "BRANIMIR" {
			delete(current.Locks, path)
			saveState()
			return true, "Otključano"
		}
		return false, fmt.Sprintf("Nisi vlasnik (Vlasnik: %s)", lock.OwnerID)
	}

	return true, "Nije bilo zaključano"
}

// --- FAZE I STATUSI ---

func SetPhase(newPhase string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	
	if current.Phase != newPhase {
		style.SystemLog("PHASE", fmt.Sprintf("Promjena faze: %s -> %s", current.Phase, newPhase))
		current.Phase = newPhase
		// Kod promjene faze, otključavamo sve fajlove da spriječimo deadlock
		current.Locks = make(map[string]FileLock)
		saveState()
	}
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
		// Resetiramo i fazu na početak dana? Ne nužno, možda projekt traje više dana.
		saveState()
	}
}

func saveState() error {
	data, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(StateFile, data, 0644)
}
