package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/comms"
	"github.com/Eris-Margeta/sustav-valter/internal/genesis" // Importiramo da možemo čitati katalog
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
	"gopkg.in/yaml.v3"
)

// AgentIdentity definira tko je agent (v4.5)
type AgentIdentity struct {
	Name        string
	RoleID      string
	RoleName    string
	SectorPath  string
	ChannelPath string
	HomePath    string
	Level       int // Hijerarhijska razina
}

// UniversalSystemPromptV45 je nova svijest agenata
const UniversalSystemPromptV45 = `
TI SI: %s
ULOGA: %s (%s)
RAZINA: %d
ENERGIJA: %d AP
VRIJEME: %s

%s

## PSIHOLOŠKI PROFIL:
%s

## ZAPOVJEDNI LANAC:
%s

## DOKTRINA v4.5 (KOLEKTIV):
Tvoje ponašanje mora biti u skladu s tvojim karakterom i pozicijom.
- **HIJERARHIJA:** Poštuj zapovjedni lanac. Naredbe nadređenih su prioritet.
- **SURADNJA:** Koristi alat 'delegate_task' za dodjelu zadataka kolegama ili podređenima.
- **SAMOSVIJEST:** Nakon važnih interakcija ili zadataka, koristi alat 'update_psychology' da zabilježiš promjene u svom stanju.
- **PROTOKOL ZAKLJUČAVANJA:** Prije 'write_file' pozovi 'lock_file'. Nakon posla, pozovi 'unlock_file'.
`

func getLivingPrompt(identity *AgentIdentity, hasMessage bool, activeTask string) string {
	state := world.GetState()
	now := time.Now().Format("15:04:05")

	psihaPath := filepath.Join(identity.HomePath, "PSIHA.yaml")
	psihaContent, _ := os.ReadFile(psihaPath)
	psihaText := string(psihaContent)

	var hierarchyInfo string
	var specialDoctrine string

	// Specijalna logika za Rukovoditelja (COO)
	if identity.RoleID == "COO" {
		hierarchyInfo = "Odgovaraš direktno Generalnom Direktoru. Vodiš Menadžment i Operativu."

		var doctrineBuilder strings.Builder
		doctrineBuilder.WriteString("## DOKTRINA RUKOVOĐENJA (DELEGIRANJE)\n")
		doctrineBuilder.WriteString("Tvoja primarna zadaća NIJE da izvršavaš operativne zadatke. Tvoja zadaća je da DELEGIRAŠ.\n")
		doctrineBuilder.WriteString("1. Analiziraj strateške ciljeve Direktora.\n")
		doctrineBuilder.WriteString("2. Identificiraj potrebne stručnjake iz Kataloga ispod.\n")
		doctrineBuilder.WriteString("3. Koristi alat 'hire_agent' da zaposliš kompletan tim.\n")
		doctrineBuilder.WriteString("4. Koristi 'delegate_task' da im dodijeliš specifične zadatke.\n\n")
		doctrineBuilder.WriteString("## KATALOG DOSTUPNIH ULOGA (RESURSI):\n")
		doctrineBuilder.WriteString("| ID ULOGE                | NAZIV ULGE                    | RAZINA | SEKTOR                     |\n")
		doctrineBuilder.WriteString("|-------------------------|-------------------------------|--------|----------------------------|\n")

		// Sortiranje ključeva radi konzistentnosti
		keys := make([]string, 0, len(genesis.SystemCatalog))
		for k := range genesis.SystemCatalog {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, key := range keys {
			bp := genesis.SystemCatalog[key]
			doctrineBuilder.WriteString(fmt.Sprintf("| %-23s | %-29s | %-6d | %-26s |\n", key, bp.RoleName, bp.Level, bp.Sector))
		}
		specialDoctrine = doctrineBuilder.String()

	} else { // Logika za sve ostale
		switch identity.Level {
		case 1:
			hierarchyInfo = "Odgovaraš direktno Generalnom Direktoru. Ti si na vrhu operativnog lanca."
		case 2:
			hierarchyInfo = "Tvoj nadređeni je Drug Branimir (COO). On ti daje strateške ciljeve."
		case 3:
			hierarchyInfo = "Tvoja nadređena je Maja (PROJECT_MANAGER). Ona ti dodjeljuje zadatke."
		default:
			hierarchyInfo = "Tvoja pozicija u hijerarhiji nije definirana. Slijedi upute Rukovoditelja (Branimir)."
		}
	}

	base := fmt.Sprintf(UniversalSystemPromptV45,
		identity.Name,
		identity.RoleName,
		identity.RoleID,
		identity.Level,
		state.Energy.CurrentAP,
		now,
		specialDoctrine,
		indent(psihaText, "  "),
		hierarchyInfo,
	)

	context := "\n## TRENUTNI KONTEKST:\n"
	if hasMessage {
		context += "- [PRIORITET] Imaš novu poruku! Analiziraj zahtjev u skladu sa svojim karakterom i hijerarhijom.\n"
	} else if activeTask != "" {
		context += fmt.Sprintf("- [AKTIVNO] Radiš na zadatku: %s.\n", activeTask)
	} else {
		context += "- [SLOBODNO] Nemaš vanjskih naredbi. Samoinicijativno pronađi posao, pomozi kolegama ili optimiziraj svoje alate.\n"
	}

	return base + context
}

func Live(brain *kernel.Brain, agentID string) {
	identity, err := loadIdentity(agentID)
	if err != nil {
		return
	}

	world.UpdateAgentStatus(identity.Name, identity.RoleID, "POKRETANJE", "Inicijalizacija...")

	inboxState, lastMsg := checkInbox(identity)
	activeTask := checkTasks(identity)

	status := "MIROVANJE"
	goal := "Čeka podražaj..."

	if inboxState == comms.StatusAgentTurn { status = "KOMUNIKACIJA"; goal = "Obrađuje poruku" }
	if activeTask != "" { status = "RAD"; goal = fmt.Sprintf("Radi: %s", filepath.Base(activeTask)) }

	world.UpdateAgentStatus(identity.Name, identity.RoleID, status, goal)

	if inboxState != comms.StatusAgentTurn && activeTask == "" {
		if identity.Level >= 3 { return }
		goal = "Proaktivni nadzor sektora"
		world.UpdateAgentStatus(identity.Name, identity.RoleID, "NADZOR", goal)
	}

	if !world.SpendEnergy("THINK") { return }

	systemPrompt := getLivingPrompt(identity, inboxState == comms.StatusAgentTurn, activeTask)

	userPrompt := "Nastavi s radom."
	if inboxState == comms.StatusAgentTurn {
		userPrompt = fmt.Sprintf("NOVA PORUKA:\n%s\n\nAnaliziraj i odgovori.", lastMsg)
	} else if activeTask != "" {
		taskContent, _ := tools.ReadFile(activeTask)
		userPrompt = fmt.Sprintf("ZADATAK (%s):\n%s\n\nIzvrši sljedeći korak.", activeTask, taskContent)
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
	if err != nil { return nil, err }

	var temp struct {
		Identitet struct {
			Ime    string `yaml:"ime"`; Sektor string `yaml:"sektor"`; Razina int `yaml:"razina"`
		} `yaml:"identitet"`
	}
	if err := yaml.Unmarshal(data, &temp); err != nil {
		return nil, fmt.Errorf("greška parsiranja DOSJE.yaml za %s: %w", agentID, err)
	}

	return &AgentIdentity{
		Name:        temp.Identitet.Ime,
		RoleID:      agentID,
		RoleName:    temp.Identitet.Ime,
		SectorPath:  temp.Identitet.Sektor,
		ChannelPath: filepath.Join(temp.Identitet.Sektor, fmt.Sprintf("KANAL_%s.md", agentID)),
		HomePath:    filepath.Join("00_SUSTAV", "AGENTI", agentID),
		Level:       temp.Identitet.Razina,
	}, nil
}

func checkInbox(id *AgentIdentity) (comms.ChannelStatus, string) {
	status, msg, _ := comms.CheckChannelState(id.ChannelPath, id.Name)
	return status, msg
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
				path := filepath.Join(taskDir, filename)
				contentBytes, _ := os.ReadFile(path)
				if !strings.Contains(string(contentBytes), "[GOTOVO]") { return path }
			}
		}
	}
	return ""
}

func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}
