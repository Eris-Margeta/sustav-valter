package monitor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/comms"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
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

func GetCurrentState() SystemState {
	state := SystemState{
		Logs: []string{},
	}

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

	// --- STATUS BRANIMIRA ---
	branimir := AgentState{Name: "BRANIMIR", Role: "UPRAVA", Status: "MIROVANJE", Action: "Nadzire sustav."}
	
	if directorFolder == "" {
		branimir.Status = "ALARM"
		branimir.Action = "ČEKA INICIJALNI SASTANAK!"
		state.Logs = append(state.Logs, fmt.Sprintf("[%s] SYSTEM: Direktor nije identificiran.", time.Now().Format("15:04")))
	} else {
		channelPath := filepath.Join("05_LJUDI", directorFolder, "KOMUNIKACIJA", "KANAL_UPRAVA.md")
		
		status, err := comms.CheckChannelState(channelPath)
		if err != nil {
			branimir.Status = "GREŠKA"
			branimir.Action = "Greška kanala."
		} else {
			switch status {
			case comms.StatusWaitingForHuman:
				// Agent je pisao zadnji. Moramo vidjeti ŠTO je napisao.
				lastMsg, _ := tools.ReadLastAgentMessage(channelPath)
				
				if strings.Contains(lastMsg, "[STATUS]") {
					branimir.Status = "RAD" // Plavo
					// Izvlačimo tekst statusa ako postoji
					lines := strings.Split(lastMsg, "\n")
					for _, l := range lines {
						if strings.Contains(l, "[STATUS]") {
							branimir.Action = strings.TrimSpace(strings.Replace(l, "[STATUS]", "", 1))
							break
						}
					}
				} else if isQuestion(lastMsg) {
					branimir.Status = "KOMUNIKACIJA" // Žuto
					branimir.Action = fmt.Sprintf("Čeka tvoj odgovor (%s)", formatName(directorFolder))
				} else {
					branimir.Status = "MIROVANJE" // Zeleno (Dao je info, nije hitno)
					branimir.Action = "Izvještaj podnesen."
				}
				
			case comms.StatusHumanReplied:
				branimir.Status = "RAD" // Plavo
				branimir.Action = "Analizira tvoj nalog..."
			case comms.StatusIdle:
				branimir.Status = "MIROVANJE"
				branimir.Action = "Sustav nominalan."
			}
		}
	}
	state.Agents = append(state.Agents, branimir)

	// Ostali agenti (placeholder)
	state.Agents = append(state.Agents, AgentState{Name: "MILKA", Role: "FINANCIJE", Status: "MIROVANJE", Action: "Arhiva uredna."})
	state.Agents = append(state.Agents, AgentState{Name: "INŽENJER", Role: "TEHNIKA", Status: "MIROVANJE", Action: "Sustavi nominalni."})

	return state
}

func formatName(slug string) string {
	name := strings.ReplaceAll(slug, "_", " ")
	// Jednostavna kapitalizacija
	words := strings.Fields(name)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

// Heuristika: Je li poruka pitanje?
func isQuestion(text string) bool {
	t := strings.TrimSpace(text)
	// Provjeravamo upitnik na kraju zadnjih par rečenica
	if strings.HasSuffix(t, "?") {
		return true
	}
	tLower := strings.ToLower(t)
	return strings.Contains(tLower, "molim odgovor") || 
		   strings.Contains(tLower, "što mislite") ||
		   strings.Contains(tLower, "očekujem upute")
}
