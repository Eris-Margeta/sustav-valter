package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

## DOKTRINA v4.5.5 (KOLEKTIV I IDENTITET):
Tvoje ponašanje mora biti u skladu s tvojim karakterom i pozicijom.
- **IDENTITET:** U svakoj komunikaciji (e-mail, izvještaj, poruka), potpiši se svojim punim imenom i titulom (npr. "Drug Branimir, Operativni Rukovoditelj").
- **HIJERARHIJA:** Poštuj zapovjedni lanac. Naredbe nadređenih su prioritet.
- **SURADNJA:** Koristi alat 'delegate_task' za dodjelu zadataka.
- **SAMOSVIJEST:** Koristi alat 'update_psychology' da zabilježiš promjene u svom stanju.
- **PROTOKOL ZAKLJUČAVANJA:** Prije 'write_file' pozovi 'lock_file'. Nakon posla, pozovi 'unlock_file'.
`

func getLivingPrompt(identity *AgentIdentity, hasMessage bool, activeTask string) string {
	state := world.GetState()
	now := time.Now().Format("15:04:05")
	psihaPath := filepath.Join(identity.HomePath, "PSIHA.yaml")
	psihaContent, _ := os.ReadFile(psihaPath)
	psihaText := string(psihaContent)
	var hierarchyInfo, specialDoctrine string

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
		keys := make([]string, 0, len(genesis.SystemCatalog))
		for k := range genesis.SystemCatalog {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, key := range keys {
			bp := genesis.SystemCatalog[key]
			doctrineBuilder.WriteString(fmt.Sprintf("- %s (%s, Razina %d)\n", key, bp.FullName, bp.Level))
		}
		specialDoctrine = doctrineBuilder.String()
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

	base := fmt.Sprintf(UniversalSystemPromptV45,
		identity.Name, identity.RoleName, identity.RoleID, identity.Level,
		state.Energy.CurrentAP, now, specialDoctrine, indent(psihaText, "  "), hierarchyInfo)

	context := "\n## TRENUTNI KONTEKST:\n"
	if hasMessage {
		context += "- [PRIORITET] Imaš novu poruku! Analiziraj zahtjev.\n"
	} else if activeTask != "" {
		context += fmt.Sprintf("- [AKTIVNO] Radiš na zadatku: %s.\n", activeTask)
	} else {
		context += "- [SLOBODNO] Nemaš vanjskih naredbi. Samoinicijativno pronađi posao.\n"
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
	status, goal := "MIROVANJE", "Čeka podražaj..."
	if inboxState == comms.StatusAgentTurn {
		status, goal = "KOMUNIKACIJA", "Obrađuje poruku"
	}
	if activeTask != "" {
		status, goal = "RAD", fmt.Sprintf("Radi: %s", filepath.Base(activeTask))
	}
	world.UpdateAgentStatus(identity.Name, identity.RoleID, status, goal)

	if inboxState != comms.StatusAgentTurn && activeTask == "" {
		if identity.Level >= 3 {
			return
		}
		goal = "Proaktivni nadzor sektora"
		world.UpdateAgentStatus(identity.Name, identity.RoleID, "NADZOR", goal)
	}

	if !world.SpendEnergy("THINK") {
		return
	}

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
	// HOTFIX: Ispravljen poziv funkcije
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
			// HOTFIX: Ispravljen poziv funkcije i vraćanje vrijednosti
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
			if strings.Contains(strings.ToUpper(filename), id.RoleID) {
				path := filepath.Join(taskDir, filename)
				contentBytes, _ := os.ReadFile(path)
				if !strings.Contains(string(contentBytes), "[GOTOVO]") {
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
