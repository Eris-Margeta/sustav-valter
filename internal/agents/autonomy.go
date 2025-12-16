package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/comms"
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
	"gopkg.in/yaml.v3"
)

// AgentIdentity definira tko je agent
type AgentIdentity struct {
	Name        string
	RoleID      string
	RoleName    string
	SectorPath  string
	ChannelPath string
	HomePath    string
}

func Live(brain *kernel.Brain, agentID string) {
	identity, err := loadIdentity(agentID)
	if err != nil {
		style.SystemLog("ERROR", fmt.Sprintf("Identitet greška %s: %v", agentID, err))
		return
	}

	inboxState, lastMsg := checkInbox(identity)
	activeTask := checkTasks(identity)
	
	status := "MIROVANJE"
	goal := "Čeka podražaj..."
	
	if inboxState == comms.StatusAgentTurn {
		status = "KOMUNIKACIJA"
		goal = "Obrađuje poruku"
	} else if activeTask != "" {
		status = "RAD"
		goal = fmt.Sprintf("Radi: %s", filepath.Base(activeTask))
	}

	// Ažuriraj globalno stanje (za TUI)
	world.UpdateAgentStatus(identity.Name, identity.RoleID, status, goal)

	// Ako nema posla i nismo u moodu za proaktivnost, preskoči da štediš energiju
	// (Možemo ovo maknuti ako želimo da troši energiju na "razmišljanje o ničemu")
	if inboxState != comms.StatusAgentTurn && activeTask == "" {
		// Ovdje bi išla logika za "Self-Improvement" (Rast)
		return 
	}

	if !world.SpendEnergy("THINK") {
		return
	}

	systemPrompt := GetLivingPrompt(identity, inboxState == comms.StatusAgentTurn, activeTask)
	
	userPrompt := "Nastavi s radom."
	if inboxState == comms.StatusAgentTurn {
		userPrompt = fmt.Sprintf("NOVA PORUKA:\n%s\n\nAnaliziraj i odgovori.", lastMsg)
	} else if activeTask != "" {
		taskContent, _ := tools.ReadFile(activeTask)
		userPrompt = fmt.Sprintf("ZADATAK (%s):\n%s\n\nIzvrši sljedeći korak.", activeTask, taskContent)
	}

	monitor.AddActivityLog(fmt.Sprintf("%s: %s", identity.Name, goal))
	
	// Koristimo tools za dohvat konteksta
	fsTree, _ := tools.GetDirectoryTree(".")
	
	response, err := brain.Think(systemPrompt, userPrompt, fsTree)
	if err != nil {
		style.SystemLog("ERROR", fmt.Sprintf("Brain greška (%s): %v", identity.Name, err))
		return
	}

	if inboxState == comms.StatusAgentTurn && response != "" {
		tools.AppendMessageToChannel(
			identity.ChannelPath,
			identity.Name,
			identity.RoleName,
			"Pošiljatelj",
			"Re: Status",
			response,
		)
		monitor.AddActivityLog(fmt.Sprintf("%s: Odgovorio na poruku.", identity.Name))
	}
}

// --- Helperi ---

func loadIdentity(agentID string) (*AgentIdentity, error) {
	if agentID == "BRANIMIR" {
		entries, _ := os.ReadDir("05_LJUDI")
		dirFolder := ""
		for _, e := range entries { if e.IsDir() { dirFolder = e.Name(); break } }
		if dirFolder == "" { return nil, fmt.Errorf("direktor nedostaje") }
		return &AgentIdentity{
			Name: "Branimir", RoleID: "COO", RoleName: "Rukovoditelj Uprave",
			SectorPath: "01_UPRAVA", ChannelPath: filepath.Join("05_LJUDI", dirFolder, "KOMUNIKACIJA", "KANAL_UPRAVA.md"), HomePath: "01_UPRAVA",
		}, nil
	}
	dosjePath := filepath.Join("00_SUSTAV", "AGENTI", agentID, "DOSJE.yaml")
	data, err := os.ReadFile(dosjePath)
	if err != nil { return nil, err }
	var temp struct { Identitet struct { Ime string `yaml:"ime"`; Sektor string `yaml:"sektor"` } `yaml:"identitet"` }
	yaml.Unmarshal(data, &temp)
	return &AgentIdentity{
		Name: temp.Identitet.Ime, RoleID: agentID, RoleName: strings.ReplaceAll(agentID, "_", " "),
		SectorPath: temp.Identitet.Sektor, ChannelPath: filepath.Join(temp.Identitet.Sektor, fmt.Sprintf("KANAL_%s.md", agentID)), HomePath: filepath.Join("00_SUSTAV", "AGENTI", agentID),
	}, nil
}

func checkInbox(id *AgentIdentity) (comms.ChannelStatus, string) {
	status, msg, _ := comms.CheckChannelState(id.ChannelPath, id.Name)
	return status, msg
}

func checkTasks(id *AgentIdentity) string {
	// Traži folder TASK_LISTE unutar sektora (npr. 04_TEHNIKA/TASK_LISTE)
	parts := strings.Split(id.SectorPath, string(os.PathSeparator))
	if len(parts) == 0 { return "" }
	
	taskDir := filepath.Join(parts[0], "TASK_LISTE")
	entries, err := os.ReadDir(taskDir)
	if err != nil { return "" }
	
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			content, _ := os.ReadFile(filepath.Join(taskDir, entry.Name()))
			// Ako zadatak NIJE gotov, vrati ga kao aktivnog
			if !strings.Contains(string(content), "[GOTOVO]") && !strings.Contains(string(content), "Status: Riješeno") {
				return filepath.Join(taskDir, entry.Name())
			}
		}
	}
	return ""
}
