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

type AgentDosje struct {
	Identitet struct {
		Ime    string `yaml:"ime"`
		Sektor string `yaml:"sektor"`
	} `yaml:"identitet"`
	Prompt string `yaml:"prompt"`
}

func StartDispatcher() {
	brain, err := InitializeBrain()
	if err != nil {
		style.SystemLog("DISPATCHER", fmt.Sprintf("FATAL: Ne mogu inicijalizirati mozak: %v", err))
		return
	}

	style.SystemLog("DISPATCHER", "Sustav za obradu poruka aktivan (Multi-Agent V2).")
	monitor.AddActivityLog("Sustav Valter (Daemon) aktiviran.")

	ticker := time.NewTicker(5 * time.Second) // Ubrzali smo tick na 5s za bolju reakciju
	for range ticker.C {
		processAllChannels(brain)
	}
}

func processAllChannels(brain *Brain) {
	// 1. Identifikacija Direktora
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
		return
	}
	directorName := formatName(directorFolder)

	// A) BRANIMIR (UPRAVA)
	branimirChannel := filepath.Join("05_LJUDI", directorFolder, "KOMUNIKACIJA", "KANAL_UPRAVA.md")
	branimirPrompt := agents.GetDirectorSystemPrompt(brain.Config.Identity.CompanyName)
	
	processSingleChannel(brain, "Branimir", "Uprava", branimirChannel, branimirPrompt, directorName)

	// B) OSTALI AGENTI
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

		data, err := os.ReadFile(dosjePath)
		if err != nil {
			continue
		}
		var dosje AgentDosje
		if err := yaml.Unmarshal(data, &dosje); err != nil {
			continue
		}

		channelPath := filepath.Join(dosje.Identitet.Sektor, fmt.Sprintf("KANAL_%s.md", agentSlug))
		
		prompt := dosje.Prompt
		if prompt == "" {
			prompt = agents.GetWorkerSystemPrompt(dosje.Identitet.Ime, "Specijalist", brain.Config.Identity.CompanyName)
		}

		// Bitno: Šaljemo ime agenta iz dosjea (npr. "Glavni Knjigovođa") da parser zna tko je vlasnik
		processSingleChannel(brain, dosje.Identitet.Ime, "Radnik", channelPath, prompt, directorName)
	}
}

func processSingleChannel(brain *Brain, agentName, role, channelPath, systemPrompt, directorName string) {
	// KLJUČNA PROMJENA: Parseru šaljemo ime agenta da zna tko je "domaćin" kanala
	status, incomingMessage, err := comms.CheckChannelState(channelPath, agentName)
	
	if err != nil {
		return 
	}

	// Reagiramo ako je red na agentu (Bilo da je pisao čovjek ILI drugi agent)
	if status == comms.StatusAgentTurn {
		style.SystemLog("DISPATCHER", fmt.Sprintf("Nova poruka za: %s", agentName))
		monitor.AddActivityLog(fmt.Sprintf("%s: Primljena nova poruka/nalog.", agentName))
		
		// --- DIJETA TOKENA ---
		fileTree, _ := tools.GetDirectoryTree(".")

		// Pripremi Prompt
		fullPrompt := fmt.Sprintf(`
%s

KONTEKST KOMUNIKACIJE:
Upravo si primio novu poruku u svoj kanal (%s).
Sadržaj poruke:
"""
%s
"""

TRENUTNA STRUKTURA DATOTEKA:
%s

ZADATAK:
1. Analiziraj poruku. Tko šalje? Što traži?
2. Izvrši potrebne radnje (read_file, google_search, write_file, run_shell).
3. Ako si gotov, napiši ODGOVOR pošiljatelju.
`, systemPrompt, channelPath, incomingMessage, fileTree)

		// Razmišljanje
		aiResponse, err := brain.Think(fullPrompt, "Obradi poruku i izvrši zadatak.", fileTree)
		
		if err != nil {
			style.SystemLog("DISPATCHER", fmt.Sprintf("Greška (%s): %v", agentName, err))
			
			if strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "Quota exceeded") {
				style.SystemLog("DISPATCHER", "KRITIČNO: Hlađenje 60s...")
				time.Sleep(60 * time.Second)
			}
			return
		}

		// Određujemo primatelja (tko nam je poslao poruku?)
		// Za sada defaultamo na "Uprava/Direktor", ali agent u odgovoru može specificirati.
		// Simplifikacija: Uvijek odgovaramo u isti kanal.
		
		err = tools.AppendMessageToChannel(
			channelPath,
			agentName,
			role,
			"Pošiljatelj Naloga", // Generički primatelj jer ne znamo točno tko je poslao (Branimir ili Human) bez dublje analize, ali to je OK za .md file
			"Re: Status izvršenja", 
			aiResponse,
		)

		if err != nil {
			style.SystemLog("DISPATCHER", fmt.Sprintf("Greška pri zapisu: %v", err))
		} else {
			style.SystemLog("DISPATCHER", fmt.Sprintf("%s je odgovorio.", agentName))
			monitor.AddActivityLog(fmt.Sprintf("%s: Zadatak obrađen.", agentName))
		}
	}
}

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
