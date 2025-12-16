package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/agents"
	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
)

func StartGameLoop() {
	cfg, err := config.LoadConfig()
	if err != nil {
		style.SystemLog("FATAL", fmt.Sprintf("Config greška: %v", err))
		return
	}

	if err := world.InitWorld(cfg); err != nil {
		style.SystemLog("FATAL", fmt.Sprintf("World greška: %v", err))
		return
	}

	brain, err := kernel.InitializeBrain()
	if err != nil {
		style.SystemLog("FATAL", fmt.Sprintf("Brain greška: %v", err))
		return
	}

	style.SystemLog("LIFE", "Sustav V.A.L.T.E.R. v4.5.1 (Organic Collective) je pokrenut.")
	monitor.AddActivityLog("Sustav prelazi u autonomni režim orkestracije.")

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		state := world.GetState()

		logPhaseStatus(state)

		if state.Energy.CurrentAP <= 0 {
			style.SystemLog("SLEEP", "Energija potrošena. Hibernacija do idućeg dana.")
			world.UpdateAgentStatus("SUSTAV", "KERNEL", "HIBERNACIJA", "Punjenje baterija...")
			continue
		}

		// Uvedena logika orkestracije
		orchestratePhases(state)

		activeAgents := scanForAgents()

		for _, agentID := range activeAgents {
			if world.GetState().Energy.CurrentAP <= 0 {
				break
			}
			agents.Live(brain, agentID)
		}
	}
}

// orchestratePhases upravlja prijelazom između faza rada.
func orchestratePhases(state world.WorldState) {
	switch state.Phase {
	case world.PhasePlanning:
		// Ako smo u fazi planiranja i pojavili su se zadaci, prelazimo u izvedbu.
		if hasPendingTasks() {
			world.SetPhase(world.PhaseExecution)
			monitor.AddActivityLog("ORKESTRATOR: Detektirani zadaci. Prelazak u fazu IZVEDBA.")
			notifyAgents("IZVEDBA")
		}
	case world.PhaseExecution:
		// Ovdje se može dodati logika za prijelaz u REVIZIJU,
		// npr., ako nema aktivnih taskova i lockova određeno vrijeme.
	case world.PhaseReview:
		// Logika za povratak u PLANIRANJE nakon završene revizije.
	}
}

func logPhaseStatus(state world.WorldState) {
	phaseIcon := "📋"
	if state.Phase == world.PhaseExecution {
		phaseIcon = "⚙️"
	}
	if state.Phase == world.PhaseReview {
		phaseIcon = "🔍"
	}

	lockCount := len(state.Locks)
	statusMsg := fmt.Sprintf("[%s %s] Locks: %d | Energy: %d AP", phaseIcon, state.Phase, lockCount, state.Energy.CurrentAP)
	style.SystemLog("ENGINE", statusMsg)
}

// hasPendingTasks provjerava postoje li aktivni zadaci u ključnim direktorijima.
func hasPendingTasks() bool {
	taskDirs := []string{
		"01_UPRAVA/TASK_LISTE",
		"04_TEHNIKA/TASK_LISTE",
		"03_KOMUNIKACIJA/TASK_LISTE",
	}

	for _, dir := range taskDirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		// Smatramo da postoje zadaci ako direktorij nije prazan.
		if len(entries) > 0 {
			// TODO: Dodati provjeru da li su zadaci [GOTOVO]
			return true
		}
	}
	return false
}

// notifyAgents je placeholder za buduću funkcionalnost obavještavanja agenata o promjeni faze.
func notifyAgents(newPhase string) {
	// Ovdje se može implementirati slanje poruke svim agentima.
	// Npr. `tools.BroadcastMessage("Sustav prelazi u fazu: " + newPhase)`
}

func scanForAgents() []string {
	var agentsList []string
	// Rukovoditelj (COO) se uvijek prvi budi
	agentsList = append(agentsList, "COO")

	entries, err := os.ReadDir("00_SUSTAV/AGENTI")
	if err == nil {
		for _, entry := range entries {
			agentID := entry.Name()
			if entry.IsDir() && agentID != "COO" { // Preskoči duplikat
				dosjePath := filepath.Join("00_SUSTAV", "AGENTI", agentID, "DOSJE.yaml")
				if _, err := os.Stat(dosjePath); err == nil {
					agentsList = append(agentsList, agentID)
				}
			}
		}
	}
	return agentsList
}
