package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

	style.SystemLog("LIFE", "Sustav V.A.L.T.E.R. v4.0 (Orchestration Engine) je pokrenut.")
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

		orchestratePhases(state)

		activeAgents := scanForAgents()

		for _, agentID := range activeAgents {
			if world.GetState().Energy.CurrentAP <= 0 { break }
			agents.Live(brain, agentID)
		}
	}
}

func orchestratePhases(state world.WorldState) {
	switch state.Phase {
	case world.PhasePlanning:
		if hasPendingTasks() {
			world.SetPhase(world.PhaseExecution)
			monitor.AddActivityLog("ORKESTRATOR: Detektirani zadaci. Prelazak u fazu IZVEDBA.")
			notifyAgents("IZVEDBA")
		}
	case world.PhaseExecution:
		if len(state.Locks) == 0 {
			// Idleness check placeholder
		}
	case world.PhaseReview:
	}
}

func logPhaseStatus(state world.WorldState) {
	phaseIcon := "📋"
	if state.Phase == world.PhaseExecution { phaseIcon = "⚙️" }
	if state.Phase == world.PhaseReview { phaseIcon = "🔍" }

	lockCount := len(state.Locks)
	statusMsg := fmt.Sprintf("[%s %s] Locks: %d | Energy: %d AP", phaseIcon, state.Phase, lockCount, state.Energy.CurrentAP)
	style.SystemLog("ENGINE", statusMsg)
}

func hasPendingTasks() bool {
	matches, _ := filepath.Glob("04_TEHNIKA/TASK_LISTE/*.md")
	if len(matches) > 0 { return true }
	matches2, _ := filepath.Glob("01_UPRAVA/TASK_LISTE/*.md")
	return len(matches2) > 0
}

func notifyAgents(newPhase string) {}

func scanForAgents() []string {
	var agentsList []string
	agentsList = append(agentsList, "BRANIMIR")
	
	entries, err := os.ReadDir("00_SUSTAV/AGENTI")
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() && !strings.HasPrefix(entry.Name(), "_") && !strings.HasPrefix(entry.Name(), ".") {
				// FIX: Provjeri ima li DOSJE.yaml prije dodavanja
				dosjePath := filepath.Join("00_SUSTAV", "AGENTI", entry.Name(), "DOSJE.yaml")
				if _, err := os.Stat(dosjePath); err == nil {
					agentsList = append(agentsList, entry.Name())
				}
			}
		}
	}
	return agentsList
}

