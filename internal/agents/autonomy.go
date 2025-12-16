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

	world.UpdateAgentStatus(identity.Name, identity.RoleID, status, goal)

	// LOGIKA BUĐENJA (Anti-Laziness Patch)
	// Ako agent nema posla, provjeri je li novi i treba li se javiti šefu.
	if inboxState != comms.StatusAgentTurn && activeTask == "" {
		if agentID != "BRANIMIR" {
			// Provjera: Je li kanal gotovo prazan (samo header)?
			info, err := os.Stat(identity.ChannelPath)
			if err == nil && info.Size() < 200 {
				// Agent se javlja na dužnost
				if world.SpendEnergy("WRITE") {
					msg := fmt.Sprintf("Druže Rukovoditelju, agent %s je na položaju. Mape su prazne. Molim radne zadatke (kreirajte task datoteku s mojim imenom).", identity.RoleName)
					
					tools.AppendMessageToChannel(
						identity.ChannelPath,
						identity.Name,
						identity.RoleName,
						"Rukovoditelj Uprave",
						"Prijava na dužnost",
						msg,
					)
					monitor.AddActivityLog(fmt.Sprintf("%s: Prijavio se na dužnost.", identity.Name))
					return
				}
			}
		}
		return 
	}

	// Za svaki LLM poziv moramo imati energiju za bar 1 misao
	if !world.SpendEnergy("THINK") {
		return
	}

	systemPrompt := GetLivingPrompt(identity, inboxState == comms.StatusAgentTurn, activeTask)
	
	userPrompt := "Nastavi s radom."
	if inboxState == comms.StatusAgentTurn {
		userPrompt = fmt.Sprintf("NOVA PORUKA:\n%s\n\nAnaliziraj i odgovori.", lastMsg)
	} else if activeTask != "" {
		taskContent, _ := tools.ReadFile(activeTask)
		userPrompt = fmt.Sprintf("ZADATAK (%s):\n%s\n\nIzvrši sljedeći korak. OBAVEZNO koristi alate (write_file, run_shell) za stvarni rad.", activeTask, taskContent)
	}

	monitor.AddActivityLog(fmt.Sprintf("%s: %s", identity.Name, goal))
	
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

// checkTasks implementira ROUTING LOGIKU da agenti ne uzimaju tuđe zadatke.
func checkTasks(id *AgentIdentity) string {
	parts := strings.Split(id.SectorPath, string(os.PathSeparator))
	if len(parts) == 0 { return "" }
	
	// Gdje tražimo zadatke?
	candidates := []string{
		filepath.Join(id.SectorPath, "TASK_LISTE"),
		filepath.Join(filepath.Dir(id.SectorPath), "TASK_LISTE"),
		filepath.Join("04_TEHNIKA", "TASK_LISTE"), 
		filepath.Join("02_FINANCIJE", "TASK_LISTE"),
		filepath.Join("01_UPRAVA", "TASK_LISTE"),
	}

	myRoleID := strings.ToUpper(id.RoleID)
	// Ključne riječi za moju ulogu (npr. DEV_FRONTEND -> [DEV, FRONTEND, WEB])
	myKeywords := extractKeywords(myRoleID)

	for _, taskDir := range candidates {
		entries, err := os.ReadDir(taskDir)
		if err != nil { continue }
		
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
				path := filepath.Join(taskDir, entry.Name())
				contentBytes, _ := os.ReadFile(path)
				content := string(contentBytes)
				filename := strings.ToUpper(entry.Name())

				// 1. Je li zadatak gotov?
				if strings.Contains(content, "[GOTOVO]") || strings.Contains(content, "Status: Riješeno") {
					continue
				}

				// 2. FILTRIRANJE (ROUTING)
				// Ako sam Branimir (COO), ne uzimam tehničke taskove osim ako me izričito ne traže
				if myRoleID == "COO" {
					if strings.Contains(filename, "DEV_") || strings.Contains(filename, "MARKETING_") {
						continue
					}
				}

				// Provjera: Piše li u sadržaju "ZADATAK ZA [NEKI_DRUGI_AGENT]"?
				// Ako piše ZADATAK ZA [MOJA_ULOGA], uzimam odmah!
				if strings.Contains(strings.ToUpper(content), "ZADATAK ZA " + myRoleID) {
					return path
				}

				// Ako piše ZADATAK ZA [NETKO_DRUGI], preskačem.
				// Ovo je ključno! Spriječava Knjigovođu da radi Frontend.
				isForOther := false
				if strings.Contains(strings.ToUpper(content), "ZADATAK ZA ") {
					// Ako piše "Zadatak za...", a nije moja uloga, pretpostavljamo da nije za mene
					isForOther = true 
					// Ali moramo biti sigurni da nije npr "Zadatak za Developera" a ja sam "Senior Backend Developer"
					for _, kw := range myKeywords {
						if strings.Contains(strings.ToUpper(content), kw) {
							isForOther = false // Ipak je za mene (fuzzy match)
							break
						}
					}
				}
				if isForOther {
					continue
				}

				// Ako nema eksplicitne dodjele, gledamo ime fajla
				// Ako ime fajla sadrži moje ključne riječi, uzimam.
				matchesKeyword := false
				for _, kw := range myKeywords {
					if strings.Contains(filename, kw) {
						matchesKeyword = true
						break
					}
				}

				if matchesKeyword {
					return path
				}
			}
		}
	}
	return ""
}

func extractKeywords(roleID string) []string {
	roleID = strings.ToUpper(roleID)
	keywords := []string{roleID}
	
	parts := strings.Split(roleID, "_")
	if len(parts) > 1 {
		keywords = append(keywords, parts...)
	}
	
	// Dodatni sinonimi
	if strings.Contains(roleID, "FRONTEND") { keywords = append(keywords, "WEB", "UI", "REACT") }
	if strings.Contains(roleID, "BACKEND") { keywords = append(keywords, "API", "BAZA", "SERVER") }
	if strings.Contains(roleID, "KNJIGOVODA") { keywords = append(keywords, "FINANCIJE", "RACUN", "PLACE") }
	if strings.Contains(roleID, "MARKETING") { keywords = append(keywords, "PRODAJA", "STRATEGIJA", "TRZISTE") }
	
	return keywords
}
