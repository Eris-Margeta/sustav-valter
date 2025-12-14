package kernel

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/agents"
	"github.com/Eris-Margeta/sustav-valter/internal/comms"
	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"gopkg.in/yaml.v3"
)

// Struktura za čitanje dosjea agenta kako bismo saznali gdje mu je kanal i tko je on
type AgentDosje struct {
	Identitet struct {
		Ime    string `yaml:"ime"`
		Sektor string `yaml:"sektor"`
	} `yaml:"identitet"`
	Prompt string `yaml:"prompt"`
}

// StartDispatcher pokreće glavnu petlju za obradu poruka svih agenata.
func StartDispatcher() {
	// 1. Inicijalizacija Mozga
	brain, err := InitializeBrain()
	if err != nil {
		style.SystemLog("DISPATCHER", fmt.Sprintf("FATAL: Ne mogu inicijalizirati mozak: %v", err))
		return
	}

	style.SystemLog("DISPATCHER", "Sustav za obradu poruka aktivan (Multi-Agent).")
	monitor.AddActivityLog("Sustav Valter (Daemon) aktiviran.")

	// Glavna petlja (Ticker 10s)
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		processAllChannels(brain)
	}
}

func processAllChannels(brain *Brain) {
	// 1. Identifikacija Direktora (Korisnika)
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
	
	if directorFolder == "" {
		return // Nema direktora, nema rada
	}
	directorName := formatName(directorFolder)

	// ---------------------------------------------------------
	// A) OBRADA UPRAVE (Drug Branimir) - Primarni Kanal
	// ---------------------------------------------------------
	branimirChannel := filepath.Join("05_LJUDI", directorFolder, "KOMUNIKACIJA", "KANAL_UPRAVA.md")
	branimirPrompt := agents.GetDirectorSystemPrompt(brain.Config.Identity.CompanyName)
	
	processSingleChannel(brain, "Branimir", "Uprava", branimirChannel, branimirPrompt, directorName)

	// ---------------------------------------------------------
	// B) OBRADA OSTALIH AGENATA (Dinamički)
	// ---------------------------------------------------------
	agentsDir := filepath.Join("00_SUSTAV", "AGENTI")
	agentEntries, err := os.ReadDir(agentsDir)
	if err != nil {
		return
	}

	for _, entry := range agentEntries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") {
			continue
		}

		agentSlug := entry.Name()
		dosjePath := filepath.Join(agentsDir, agentSlug, "DOSJE.yaml")

		// Učitaj podatke o agentu
		data, err := os.ReadFile(dosjePath)
		if err != nil {
			continue
		}
		var dosje AgentDosje
		if err := yaml.Unmarshal(data, &dosje); err != nil {
			continue
		}

		// Odredi putanju kanala: {SEKTOR}/KANAL_{AGENT_SLUG}.md
		// npr. 02_FINANCIJE/KANAL_KNJIGOVODA.md
		channelPath := filepath.Join(dosje.Identitet.Sektor, fmt.Sprintf("KANAL_%s.md", agentSlug))

		// Ako agent nema prompt u dosjeu, generiraj generički (fallback)
		prompt := dosje.Prompt
		if prompt == "" {
			prompt = agents.GetWorkerSystemPrompt(dosje.Identitet.Ime, "Specijalist", brain.Config.Identity.CompanyName)
		}

		processSingleChannel(brain, dosje.Identitet.Ime, "Radnik", channelPath, prompt, directorName)
	}
}

// processSingleChannel sadrži logiku obrade jedne komunikacijske linije
func processSingleChannel(brain *Brain, agentName, role, channelPath, systemPrompt, directorName string) {
	// Provjeri status kanala
	status, err := comms.CheckChannelState(channelPath)
	if err != nil {
		// Tiho ignoriraj greške čitanja (možda kanal još ne postoji)
		return 
	}

	// Ako je čovjek odgovorio, reagiraj!
	if status == comms.StatusHumanReplied {
		style.SystemLog("DISPATCHER", fmt.Sprintf("Nalog za agenta %s detektiran.", agentName))
		monitor.AddActivityLog(fmt.Sprintf("%s: Primljen nalog od direktora.", agentName))
		
		// Pročitaj što je direktor napisao
		userReply, err := tools.ReadLastMessageContent(channelPath)
		if err != nil {
			style.SystemLog("DISPATCHER", fmt.Sprintf("Greška pri čitanju odgovora: %v", err))
			return
		}

		// --- DIJETA TOKENA: Učitavamo samo stablo ---
		fileTree, _ := tools.GetDirectoryTree(".")

		// Pripremi Prompt
		fullPrompt := fmt.Sprintf(`
%s

KONTEKST SITUACIJE:
Vodiš asinkronu komunikaciju s direktorom putem datoteke.
Direktor je upravo odgovorio na tvoju prethodnu poruku.
Njegov odgovor je: "%s"

TRENUTNA STRUKTURA DATOTEKA:
%s

ZADATAK:
1. Analiziraj odgovor.
2. Ako trebaš informacije, KORISTI ALATE (read_file, google_search).
3. Ako trebaš nešto napraviti, KORISTI ALATE (write_file, run_shell).
4. Napiši povratnu poruku koja će biti zapisana u datoteku.
`, systemPrompt, userReply, fileTree)

		// Razmišljanje
		aiResponse, err := brain.Think(fullPrompt, "Obradi odgovor i izvrši potrebne radnje.", fileTree)
		
		// --- SAFETY BLOCK ---
		if err != nil {
			style.SystemLog("DISPATCHER", fmt.Sprintf("AI Greška (%s): %v", agentName, err))
			monitor.AddActivityLog(fmt.Sprintf("%s: Greška u procesu razmišljanja.", agentName))
			
			if strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "Quota exceeded") {
				style.SystemLog("DISPATCHER", "KRITIČNO: Hlađenje sustava 60 sekundi...")
				time.Sleep(60 * time.Second)
			}
			return
		}

		// Zapiši odgovor u kanal
		err = tools.AppendMessageToChannel(
			channelPath,
			agentName,
			role,
			directorName,
			"Re: Odgovor na upit", 
			aiResponse,
		)

		if err != nil {
			style.SystemLog("DISPATCHER", fmt.Sprintf("Greška pri zapisu odgovora: %v", err))
		} else {
			style.SystemLog("DISPATCHER", fmt.Sprintf("%s je odgovorio.", agentName))
			monitor.AddActivityLog(fmt.Sprintf("%s: Zadatak izvršen / Odgovor poslan.", agentName))
		}
	}
}

// Helper
func formatName(slug string) string {
	name := strings.ReplaceAll(slug, "_", " ")
	words := strings.Fields(name)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}
