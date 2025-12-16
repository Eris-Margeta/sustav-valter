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

	// Inicijalizacija svijeta (Energija, Faze)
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

	style.SystemLog("LIFE", "Sustav V.A.L.T.E.R. v3.2 (Orchestration Engine) je pokrenut.")
	monitor.AddActivityLog("Sustav prelazi u autonomni režim orkestracije.")

	// Game Loop Ticker (Srce kuca svakih 10 sekundi)
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		state := world.GetState()

		// 1. ISCRTAVANJE STATUSA (Orkestracija)
		logPhaseStatus(state)

		// 2. PROVJERA ENERGIJE
		if state.Energy.CurrentAP <= 0 {
			style.SystemLog("SLEEP", "Energija potrošena. Hibernacija do idućeg dana.")
			world.UpdateAgentStatus("SUSTAV", "KERNEL", "HIBERNACIJA", "Punjenje baterija...")
			// U pravom daemonu ovdje ne bi bio 'continue' nego dugo spavanje, 
			// ali za potrebe simulacije samo preskačemo logiku.
			continue
		}

		// 3. ORKESTRACIJA FAZA (Automatski prijelazi)
		orchestratePhases(state)

		// 4. SKENIRANJE AGENATA
		activeAgents := scanForAgents()

		// 5. POKRETANJE AGENATA (Tick)
		for _, agentID := range activeAgents {
			// Double-check energije prije svakog agenta
			if world.GetState().Energy.CurrentAP <= 0 { break }
			
			// Pozivamo autonomiju (koja sada provjerava Fazu unutar agents.Live)
			agents.Live(brain, agentID)
		}
	}
}

// orchestratePhases upravlja automatskim prijelazom između faza
func orchestratePhases(state world.WorldState) {
	// Logic:
	// PLANIRANJE -> IZVEDBA: Ako postoje zadaci u mapama, a faza je Planiranje.
	// IZVEDBA -> REVIZIJA: Ako nema lockova i (pojednostavljeno) inboxi su prazni.
	
	switch state.Phase {
	case world.PhasePlanning:
		// Provjeri ima li zadataka u TASK_LISTE (bilo gdje)
		if hasPendingTasks() {
			world.SetPhase(world.PhaseExecution)
			monitor.AddActivityLog("ORKESTRATOR: Detektirani zadaci. Prelazak u fazu IZVEDBA.")
			notifyAgents("IZVEDBA")
		}

	case world.PhaseExecution:
		// Ako nema aktivnih lockova duže vrijeme, možda je gotovo?
		// Ovo je tricky za automatizirati bez QA.
		// Za sada, neka Branimir ili QA ručno prebace u Reviziju, ili ako je prošlo puno vremena bez akcije.
		if len(state.Locks) == 0 {
			// Ovdje bi mogla ići logika "Idleness Check"
		}
	
	case world.PhaseReview:
		// QA mora odobriti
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
	// Brza provjera: Postoji li ijedan .md fajl u nekom TASK_LISTE folderu koji ne sadrži "GOTOVO"?
	// Zbog performansi nećemo skenirati sve, nego samo tehniku za primjer.
	matches, _ := filepath.Glob("04_TEHNIKA/TASK_LISTE/*.md")
	if len(matches) > 0 {
		return true
	}
	matches2, _ := filepath.Glob("01_UPRAVA/TASK_LISTE/*.md")
	return len(matches2) > 0
}

func notifyAgents(newPhase string) {
	// Ovdje bismo mogli poslati broadcast poruku, ali agenti ionako provjeravaju State.
}

func scanForAgents() []string {
	var agentsList []string
	
	// Branimir je uvijek prisutan
	agentsList = append(agentsList, "BRANIMIR")
	
	// Skeniraj foldere
	entries, err := os.ReadDir("00_SUSTAV/AGENTI")
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() && !strings.HasPrefix(entry.Name(), "_") && !strings.HasPrefix(entry.Name(), ".") {
				// Generički agenti (ime foldera = ID)
				agentsList = append(agentsList, entry.Name())
			}
		}
	}
	
	// Dodajemo virtualne role iz Kataloga ako su zaposleni (provjera postoji li folder)
	// Ali gore navedeni scan to već pokriva jer 'hire_agent' kreira folder u 00_SUSTAV/AGENTI.
	
	return agentsList
}
