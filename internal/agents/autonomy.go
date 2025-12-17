package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/comms"
	"github.com/Eris-Margeta/sustav-valter/internal/genesis"
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
	"gopkg.in/yaml.v3"
)

type AgentIdentity struct {
	Name        string // Puno ime, npr. "Drug Branimir"
	RoleID      string // npr. "COO"
	RoleName    string // npr. "Operativni Rukovoditelj"
	SectorPath  string
	ChannelPath string
	HomePath    string
	Level       int
}

func getLivingPrompt(identity *AgentIdentity, hasMessage bool, activeTask string) string {
	state := world.GetState()
	now := time.Now().Format("15:04:05")
	
	// Učitavanje psihološkog profila
	psihaPath := filepath.Join(identity.HomePath, "PSIHA.yaml")
	psihaContent, _ := os.ReadFile(psihaPath)
	psihaText := string(psihaContent)
	
	var hierarchyInfo string
	
	// Učitavanje instinkata iz kataloga (DNK)
	var instincts string
	if bp, ok := genesis.GetBlueprint(identity.RoleID); ok {
		instincts = bp.Instincts
	} else {
		instincts = "Nema definiranih instinkata. Koristi opći zdrav razum."
	}

	// Hijerarhija
	if identity.RoleID == "COO" {
		hierarchyInfo = "Odgovaraš direktno Generalnom Direktoru. Vodiš Menadžment i Operativu."
	} else {
		switch identity.Level {
		case 1:
			hierarchyInfo = "Odgovaraš direktno Generalnom Direktoru. Ti si na vrhu operativnog lanca."
		case 2:
			hierarchyInfo = "Tvoj nadređeni je Drug Branimir (COO). On ti daje strateške ciljeve."
		case 3:
			hierarchyInfo = "Tvoja nadređena je Maja (PROJECT_MANAGER). Ona ti dodjeljuje zadatke."
		default:
			hierarchyInfo = "Slijedi upute Rukovoditelja (Branimir)."
		}
	}

	// Detekcija okoline (OS)
	osInfo := fmt.Sprintf("%s (%s)", runtime.GOOS, runtime.GOARCH)

	// Konstrukcija prompta s novim parametrima (v4.5.7)
	base := fmt.Sprintf(UniversalSystemPromptV457,
		identity.Name, 
		identity.RoleID, // Uloga (COO)
		identity.RoleName, // Puni naziv uloge
		identity.Level,
		state.Energy.CurrentAP,
		osInfo, // Okolina
		now, 
		indent(instincts, "  "), // DNA Instinkti
		indent(psihaText, "  "), 
		hierarchyInfo)

	context := "\n## TRENUTNI KONTEKST:\n"
	if hasMessage {
		context += "- [PRIORITET] Imaš novu poruku! Analiziraj zahtjev.\n"
	} else if activeTask != "" {
		context += fmt.Sprintf("- [AKTIVNO] Radiš na zadatku: %s.\n", activeTask)
	} else {
		context += "- [SLOBODNO] Nemaš vanjskih naredbi. Provjeri PM ploču ('pm_read_board') za nove zadatke.\n"
	}
	return base + context
}

func Live(brain *kernel.Brain, agentID string) {
	identity, err := loadIdentity(agentID)
	if err != nil {
		return
	}

	// FIX v4.5.7: Koristimo RoleID kao ključ za status da bi TUI radio ispravno
	world.UpdateAgentStatus(identity.RoleID, identity.RoleName, "POKRETANJE", "Inicijalizacija...")
	
	inboxState, lastMsg := checkInbox(identity)
	activeTask := checkTasks(identity)
	
	status, goal := "MIROVANJE", "Čeka podražaj..."
	if inboxState == comms.StatusAgentTurn {
		status, goal = "KOMUNIKACIJA", "Obrađuje poruku"
	}
	if activeTask != "" {
		status, goal = "RAD", fmt.Sprintf("Radi: %s", filepath.Base(activeTask))
	}
	
	world.UpdateAgentStatus(identity.RoleID, identity.RoleName, status, goal)

	// Ako nema posla i nismo u komunikaciji
	if inboxState != comms.StatusAgentTurn && activeTask == "" {
		// Više razine rade proaktivno
		if identity.Level >= 3 {
			// Niže razine (radnici) miruju da štede energiju
			return
		}
		goal = "Analiza PM ploče"
		world.UpdateAgentStatus(identity.RoleID, identity.RoleName, "NADZOR", goal)
	}

	// Naplata se vrši u Brain.Think, ovdje samo provjeravamo ima li smisla zvati
	if world.GetState().Energy.CurrentAP <= 0 {
		return
	}

	systemPrompt := getLivingPrompt(identity, inboxState == comms.StatusAgentTurn, activeTask)
	
	userPrompt := "Provjeri stanje PM ploče i nastavi s radom."
	if inboxState == comms.StatusAgentTurn {
		userPrompt = fmt.Sprintf("NOVA PORUKA:\n%s\n\nAnaliziraj i odgovori.", lastMsg)
	} else if activeTask != "" {
		taskContent, _ := tools.ReadFile(activeTask)
		userPrompt = fmt.Sprintf("ZADATAK (%s):\n%s\n\nIzvrši sljedeći korak. Koristi 'pm_update_status' za bilježenje napretka.", activeTask, taskContent)
	}

	monitor.AddActivityLog(fmt.Sprintf("%s: %s", identity.Name, goal))
	fsTree, _ := tools.GetDirectoryTree(".")

	response, err := brain.Think(identity.RoleID, systemPrompt, userPrompt, fsTree)
	if err != nil {
		style.SystemLog("ERROR", fmt.Sprintf("Brain greška (%s): %v", identity.Name, err))
		return
	}

	if inboxState == comms.StatusAgentTurn && response != "" {
		tools.AppendMessageToChannel(identity.ChannelPath, identity.Name, identity.RoleName, "Pošiljatelj", "Re: Status", response)
		monitor.AddActivityLog(fmt.Sprintf("%s: Odgovorio na poruku.", identity.Name))
	}
}

func loadIdentity(agentID string) (*AgentIdentity, error) {
	dosjePath := filepath.Join("00_SUSTAV", "AGENTI", agentID, "DOSJE.yaml")
	data, err := os.ReadFile(dosjePath)
	if err != nil {
		return nil, err
	}

	var temp struct {
		Identitet struct {
			Ime    string `yaml:"ime"`
			Sektor string `yaml:"sektor"`
			Razina int    `yaml:"razina"`
		} `yaml:"identitet"`
	}
	if err := yaml.Unmarshal(data, &temp); err != nil {
		return nil, fmt.Errorf("greška parsiranja DOSJE.yaml za %s: %w", agentID, err)
	}

	blueprint, ok := genesis.GetBlueprint(agentID)
	roleName := "Nepoznata uloga"
	if ok {
		roleName = blueprint.RoleName
	}

	return &AgentIdentity{
		Name:        temp.Identitet.Ime,
		RoleID:      agentID,
		RoleName:    roleName,
		SectorPath:  temp.Identitet.Sektor,
		ChannelPath: filepath.Join(temp.Identitet.Sektor, fmt.Sprintf("KANAL_%s.md", agentID)),
		HomePath:    filepath.Join("00_SUSTAV", "AGENTI", agentID),
		Level:       temp.Identitet.Razina,
	}, nil
}

func checkInbox(id *AgentIdentity) (comms.ChannelStatus, string) {
	status, msg, _ := comms.CheckChannelState(id.ChannelPath, id.Name)
	if status == comms.StatusAgentTurn {
		return status, msg
	}

	if id.RoleID == "COO" {
		var directorDir string
		entries, _ := os.ReadDir("05_LJUDI")
		for _, e := range entries {
			if e.IsDir() {
				directorDir = e.Name()
				break
			}
		}

		if directorDir != "" {
			kanalUpravaPath := filepath.Join("05_LJUDI", directorDir, "KOMUNIKACIJA", "KANAL_UPRAVA.md")
			status, msg, _ := comms.CheckChannelState(kanalUpravaPath, id.Name)
			return status, msg
		}
	}

	return comms.StatusIdle, ""
}


func checkTasks(id *AgentIdentity) string {
	taskDir := filepath.Join(id.SectorPath, "TASK_LISTE")
	if _, err := os.Stat(taskDir); os.IsNotExist(err) {
		taskDir = filepath.Join("01_UPRAVA", "TASK_LISTE")
	}
	entries, err := os.ReadDir(taskDir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		filename := entry.Name()
		if !entry.IsDir() && strings.HasSuffix(filename, ".md") {
			// Provjeravamo je li task dodijeljen ovoj ulozi
			if strings.Contains(strings.ToUpper(filename), id.RoleID) {
				path := filepath.Join(taskDir, filename)
				contentBytes, _ := os.ReadFile(path)
				// Ako nije gotov, to je aktivni task
				if !strings.Contains(string(contentBytes), "[GOTOVO]") && !strings.Contains(string(contentBytes), "[RIJEŠENO]") {
					return path
				}
			}
		}
	}
	return ""
}

func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}
