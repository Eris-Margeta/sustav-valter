package agents

import (
	"fmt"
	"math/rand"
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
	Name        string 
	RoleID      string 
	RoleName    string 
	SectorPath  string
	ChannelPath string
	HomePath    string
	Level       int
}

// ShouldWakeUp (V4.5.9) - Promjena + Heartbeat
func ShouldWakeUp(identity *AgentIdentity) (bool, string) {
	state := world.GetState()
	agentState, exists := state.Agents[identity.RoleID]
	
	if !exists { return true, "Inicijalizacija" }

	lastCheck := agentState.LastProcessedTime

	// 1. PROVJERA KANALA (INBOX)
	info, err := os.Stat(identity.ChannelPath)
	if err == nil && info.ModTime().After(lastCheck) {
		return true, "Novi sadržaj u kanalu"
	}

	// 2. PROVJERA AKTIVNIH ZADATAKA
	activeTask := checkTasks(identity)
	if activeTask != "" {
		taskInfo, err := os.Stat(activeTask)
		if err == nil && taskInfo.ModTime().After(lastCheck) {
			return true, fmt.Sprintf("Promjena na zadatku %s", filepath.Base(activeTask))
		}
	}

	// 3. PROVJERA DIREKTORSKOG KANALA (Samo za COO)
	if identity.RoleID == "COO" {
		entries, _ := os.ReadDir("05_LJUDI")
		for _, e := range entries {
			if e.IsDir() {
				kp := filepath.Join("05_LJUDI", e.Name(), "KOMUNIKACIJA", "KANAL_UPRAVA.md")
				ki, err := os.Stat(kp)
				if err == nil && ki.ModTime().After(lastCheck) {
					return true, "Direktor se javio"
				}
			}
		}
	}

	// 4. BIORITAM (HEARTBEAT) - NOVO v4.5.9
	// Ako je prošlo previše vremena od zadnje provjere, probudi se.
	// Koristimo randomizaciju da se ne probude svi u istu sekundu.
	
	// Generiramo "seed" na temelju imena agenta da svaki ima svoj ritam
	seed := int64(0)
	for _, char := range identity.Name { seed += int64(char) }
	r := rand.New(rand.NewSource(time.Now().UnixNano() + seed))

	// Interval između 2 i 5 minuta
	minMinutes := 2
	maxMinutes := 5
	randomMinutes := r.Intn(maxMinutes - minMinutes + 1) + minMinutes
	
	heartbeatInterval := time.Duration(randomMinutes) * time.Minute

	// Ako ima aktivan zadatak, budi se češće (svake 1-2 minute) da završi posao
	if activeTask != "" {
		heartbeatInterval = time.Duration(r.Intn(60)+60) * time.Second 
	}

	if time.Since(lastCheck) > heartbeatInterval {
		return true, fmt.Sprintf("Bioritam (%v)", heartbeatInterval)
	}

	return false, ""
}

func getLivingPrompt(identity *AgentIdentity, hasMessage bool, activeTask string) string {
	state := world.GetState()
	now := time.Now().Format("15:04:05")
	
	psihaPath := filepath.Join(identity.HomePath, "PSIHA.yaml")
	psihaContent, _ := os.ReadFile(psihaPath)
	psihaText := string(psihaContent)
	
	var instincts string
	if bp, ok := genesis.GetBlueprint(identity.RoleID); ok {
		instincts = bp.Instincts
	} else {
		instincts = "Nema definiranih instinkata."
	}

	var hierarchyInfo string
	if identity.RoleID == "COO" {
		hierarchyInfo = "Odgovaraš direktno Generalnom Direktoru."
	} else {
		hierarchyInfo = "Slijedi upute Rukovoditelja (Branimir)."
	}

	osInfo := fmt.Sprintf("%s (%s)", runtime.GOOS, runtime.GOARCH)

	energyWarning := ""
	if state.Energy.CurrentAP < world.EnergySoftLimit {
		energyWarning = "\n⚠️ UPOZORENJE: ENERGIJA JE PRI KRAJU. ZAVRŠI ZAPOČETO I PREKINI RAD."
	}

	// Ubacujemo eksplicitnu instrukciju za radnike
	heartbeatMsg := ""
	if activeTask != "" {
		heartbeatMsg = "\n[STATUS: ZAPOSLEN] Imaš aktivan zadatak. Ako si se probudio zbog Bioritma, to znači da moraš nastaviti raditi na njemu dok ne bude GOTOV."
	}

	base := fmt.Sprintf(UniversalSystemPromptV458,
		identity.Name, 
		identity.RoleID, 
		identity.RoleName, 
		identity.Level,
		state.Energy.CurrentAP,
		energyWarning, 
		osInfo, 
		now, 
		indent(instincts, "  "), 
		indent(psihaText, "  "), 
		hierarchyInfo)

	context := "\n## TRENUTNI KONTEKST:\n" + heartbeatMsg
	if hasMessage {
		context += "- [PRIORITET] Imaš novu poruku! Analiziraj zahtjev.\n"
	} else if activeTask != "" {
		context += fmt.Sprintf("- [AKTIVNO] Radiš na zadatku: %s.\n", activeTask)
	} else {
		context += "- [SLOBODNO] Provjeri PM ploču ('pm_read_board'). Ako nemaš zadataka, vrati se u mirovanje.\n"
	}
	return base + context
}

func Live(brain *kernel.Brain, agentID string) {
	identity, err := loadIdentity(agentID)
	if err != nil { return }

	shouldWake, reason := ShouldWakeUp(identity)
	
	if !shouldWake {
		world.UpdateAgentStatus(identity.RoleID, identity.RoleName, "MIROVANJE", "Čeka promjenu ili bioritam...")
		return
	}

	monitor.AddDebugLog("WAKEUP", fmt.Sprintf("%s se budi: %s", identity.Name, reason))
	
	inboxState, lastMsg := checkInbox(identity)
	activeTask := checkTasks(identity)
	
	status, goal := "BUĐENJE", reason
	if inboxState == comms.StatusAgentTurn {
		status, goal = "KOMUNIKACIJA", "Obrađuje poruku"
	}
	if activeTask != "" {
		status, goal = "RAD", fmt.Sprintf("Radi: %s", filepath.Base(activeTask))
	}
	
	world.UpdateAgentStatus(identity.RoleID, identity.RoleName, status, goal)

	if world.GetState().Energy.CurrentAP <= world.EnergyCritical {
		monitor.AddActivityLog(fmt.Sprintf("%s: Prekid rada (Energy Critical).", identity.Name))
		return
	}

	systemPrompt := getLivingPrompt(identity, inboxState == comms.StatusAgentTurn, activeTask)
	
	userPrompt := fmt.Sprintf("Razlog buđenja: %s. Nastavi s radom ili provjeri stanje.", reason)
	if inboxState == comms.StatusAgentTurn {
		userPrompt = fmt.Sprintf("NOVA PORUKA:\n%s\n\nAnaliziraj i odgovori.", lastMsg)
	} else if activeTask != "" {
		taskContent, _ := tools.ReadFile(activeTask)
		userPrompt = fmt.Sprintf("ZADATAK (%s):\n%s\n\nNastavi s izvršavanjem. Ako si gotov, označi kao DONE.", activeTask, taskContent)
	}

	monitor.AddActivityLog(fmt.Sprintf("%s: %s", identity.Name, goal))
	fsTree, _ := tools.GetDirectoryTree(".")

	response, err := brain.Think(identity.RoleID, systemPrompt, userPrompt, fsTree)
	if err != nil {
		style.SystemLog("ERROR", fmt.Sprintf("Brain greška (%s): %v", identity.Name, err))
		return
	}

	world.MarkAgentProcessed(identity.RoleID)

	if inboxState == comms.StatusAgentTurn && response != "" {
		tools.AppendMessageToChannel(identity.ChannelPath, identity.Name, identity.RoleName, "Pošiljatelj", "Re: Status", response)
		monitor.AddActivityLog(fmt.Sprintf("%s: Odgovorio na poruku.", identity.Name))
	}
}

func loadIdentity(agentID string) (*AgentIdentity, error) {
	dosjePath := filepath.Join("00_SUSTAV", "AGENTI", agentID, "DOSJE.yaml")
	data, err := os.ReadFile(dosjePath)
	if err != nil { return nil, err }

	var temp struct {
		Identitet struct {
			Ime    string `yaml:"ime"`
			Sektor string `yaml:"sektor"`
			Razina int    `yaml:"razina"`
		} `yaml:"identitet"`
	}
	if err := yaml.Unmarshal(data, &temp); err != nil {
		return nil, fmt.Errorf("greška DOSJE.yaml: %w", err)
	}

	blueprint, ok := genesis.GetBlueprint(agentID)
	roleName := "Nepoznata uloga"
	if ok { roleName = blueprint.RoleName }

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
	if status == comms.StatusAgentTurn { return status, msg }

	if id.RoleID == "COO" {
		var directorDir string
		entries, _ := os.ReadDir("05_LJUDI")
		for _, e := range entries { if e.IsDir() { directorDir = e.Name(); break } }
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
	if err != nil { return "" }
	for _, entry := range entries {
		filename := entry.Name()
		if !entry.IsDir() && strings.HasSuffix(filename, ".md") {
			if strings.Contains(strings.ToUpper(filename), id.RoleID) {
				contentBytes, _ := os.ReadFile(filepath.Join(taskDir, filename))
				if !strings.Contains(string(contentBytes), "[GOTOVO]") && !strings.Contains(string(contentBytes), "[RIJEŠENO]") {
					return filepath.Join(taskDir, filename)
				}
			}
		}
	}
	return ""
}

func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}
