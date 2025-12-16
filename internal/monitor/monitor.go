package monitor

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/comms"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"gopkg.in/yaml.v3"
)

// AgentState opisuje što agent trenutno radi
type AgentState struct {
	Name   string
	Role   string
	Status string // MIROVANJE, KOMUNIKACIJA, RAD, GREŠKA, ALARM
	Action string
}

type SystemState struct {
	Agents []AgentState
	Logs   []string
}

// DosjeStruct za čitanje YAML-a
type DosjeStruct struct {
	Identitet struct {
		Ime    string `yaml:"ime"`
		Sektor string `yaml:"sektor"`
	} `yaml:"identitet"`
}

func GetCurrentState() SystemState {
	state := SystemState{
		Logs:   []string{},
		Agents: []AgentState{},
	}

	// 1. PRONAĐI DIREKTORA (Za Branimira)
	directorFolder := ""
	entries, err := os.ReadDir("05_LJUDI")
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				directorFolder = entry.Name()
				break
			}
		}
	}

	// --- A) STATUS BRANIMIRA (UPRAVA) ---
	branimir := AgentState{Name: "BRANIMIR", Role: "UPRAVA (COO)", Status: "MIROVANJE", Action: "Nadzire sustav."}
	
	if directorFolder == "" {
		branimir.Status = "ALARM"
		branimir.Action = "ČEKA INICIJALNI SASTANAK!"
		state.Logs = append(state.Logs, fmt.Sprintf("[%s] SYSTEM: Direktor nije identificiran.", time.Now().Format("15:04")))
	} else {
		channelPath := filepath.Join("05_LJUDI", directorFolder, "KOMUNIKACIJA", "KANAL_UPRAVA.md")
		updateAgentStatus(&branimir, channelPath)
	}
	state.Agents = append(state.Agents, branimir)

	// --- B) STATUS OSTALIH AGENATA (Dinamički) ---
	agentsDir := filepath.Join("00_SUSTAV", "AGENTI")
	agentEntries, err := os.ReadDir(agentsDir)
	
	if err == nil {
		for _, entry := range agentEntries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") {
				continue
			}

			// 1. Učitaj Dosje
			dosjePath := filepath.Join(agentsDir, entry.Name(), "DOSJE.yaml")
			var dosje DosjeStruct
			
			// Default values
			agentName := strings.ReplaceAll(entry.Name(), "_", " ")
			sectorPath := "00_SUSTAV/AGENTI/_GENERAL"

			data, err := os.ReadFile(dosjePath)
			if err == nil {
				if yaml.Unmarshal(data, &dosje) == nil {
					if dosje.Identitet.Ime != "" { agentName = dosje.Identitet.Ime }
					if dosje.Identitet.Sektor != "" { sectorPath = dosje.Identitet.Sektor }
				}
			}

			// 2. Definiraj Kanal
			channelPath := filepath.Join(sectorPath, fmt.Sprintf("KANAL_%s.md", entry.Name()))

			// 3. Kreiraj stanje
			agent := AgentState{
				Name:   strings.ToUpper(agentName),
				Role:   entry.Name(),
				Status: "MIROVANJE",
				Action: "Spreman.",
			}

			// 4. Ažuriraj stanje iz kanala
			updateAgentStatus(&agent, channelPath)
			
			state.Agents = append(state.Agents, agent)
		}
	}

	// Sortiraj agente po imenu da ne skaču po ekranu
	sort.Slice(state.Agents, func(i, j int) bool {
		// Branimir uvijek prvi
		if state.Agents[i].Name == "BRANIMIR" { return true }
		if state.Agents[j].Name == "BRANIMIR" { return false }
		return state.Agents[i].Name < state.Agents[j].Name
	})

	return state
}

// updateAgentStatus čita kanal i određuje boju/status agenta
func updateAgentStatus(agent *AgentState, channelPath string) {
	// FIX: Prosljeđujemo ime agenta i očekujemo 3 povratne vrijednosti
	status, _, err := comms.CheckChannelState(channelPath, agent.Name)
	if err != nil {
		// Ako kanal ne postoji, možda je tek kreiran
		agent.Status = "MIROVANJE" 
		return
	}

	switch status {
	// FIX: Koristimo nove konstante (StatusUserTurn umjesto StatusWaitingForHuman)
	case comms.StatusUserTurn:
		// Agent je pisao zadnji. Što je rekao?
		lastMsg, _ := tools.ReadLastAgentMessage(channelPath)
		
		if strings.Contains(lastMsg, "[STATUS]") {
			agent.Status = "RAD" // Plavo (Radi nešto dugotrajno)
			agent.Action = extractStatus(lastMsg)
		} else if isQuestion(lastMsg) {
			agent.Status = "KOMUNIKACIJA" // Žuto (Čeka odgovor)
			agent.Action = "Čeka tvoj odgovor..."
		} else {
			agent.Status = "MIROVANJE" // Zeleno (Dao je info, gotov je)
			agent.Action = "Zadatak izvršen."
		}
		
	// FIX: Koristimo nove konstante (StatusAgentTurn umjesto StatusHumanReplied)
	case comms.StatusAgentTurn:
		agent.Status = "RAD" // Plavo
		agent.Action = "Obrada naloga..."
		
	case comms.StatusIdle:
		agent.Status = "MIROVANJE"
		agent.Action = "Sustav nominalan."
	}
}

// Heuristika: Je li poruka pitanje?
func isQuestion(text string) bool {
	t := strings.TrimSpace(text)
	if strings.HasSuffix(t, "?") { return true }
	tLower := strings.ToLower(t)
	return strings.Contains(tLower, "molim odgovor") || 
		   strings.Contains(tLower, "što mislite") ||
		   strings.Contains(tLower, "očekujem upute")
}

func extractStatus(msg string) string {
	lines := strings.Split(msg, "\n")
	for _, l := range lines {
		if strings.Contains(l, "[STATUS]") {
			return strings.TrimSpace(strings.Replace(l, "[STATUS]", "", 1))
		}
	}
	return "Procesiranje..."
}
