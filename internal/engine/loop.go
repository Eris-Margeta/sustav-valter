package engine

import (
	"fmt"
	"os"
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

	// Inicijalizacija svijeta (Energija)
	if err := world.InitWorld(cfg); err != nil {
		style.SystemLog("FATAL", fmt.Sprintf("World greška: %v", err))
		return
	}

	// Inicijalizacija mozga
	brain, err := kernel.InitializeBrain()
	if err != nil {
		style.SystemLog("FATAL", fmt.Sprintf("Brain greška: %v", err))
		return
	}

	style.SystemLog("LIFE", "Sustav V.A.L.T.E.R. v3.0 (Living Engine) je pokrenut.")
	monitor.AddActivityLog("Sustav prelazi u autonomni režim rada.")

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	// GLAVNA PETLJA ŽIVOTA
	for range ticker.C {
		state := world.GetState()

		// 1. Provjera Energije
		if state.Energy.CurrentAP <= 0 {
			style.SystemLog("SLEEP", "Energija potrošena. Hibernacija.")
			world.UpdateAgentStatus("SUSTAV", "KERNEL", "HIBERNACIJA", "Čeka obnovu")
			continue
		}

		// 2. Skeniranje agenata
		activeAgents := scanForAgents()

		// 3. Pokretanje agenata
		for _, agentID := range activeAgents {
			if world.GetState().Energy.CurrentAP <= 0 { break }
			
			// Pozivamo autonomiju
			agents.Live(brain, agentID)
		}
	}
}

func scanForAgents() []string {
	var agentsList []string
	agentsList = append(agentsList, "BRANIMIR")
	entries, err := os.ReadDir("00_SUSTAV/AGENTI")
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() && !strings.HasPrefix(entry.Name(), "_") && !strings.HasPrefix(entry.Name(), ".") {
				agentsList = append(agentsList, entry.Name())
			}
		}
	}
	return agentsList
}
