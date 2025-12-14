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
)

// StartDispatcher pokreće glavnu petlju za obradu poruka.
func StartDispatcher() {
	// 1. Inicijalizacija Mozga
	brain, err := InitializeBrain()
	if err != nil {
		style.SystemLog("DISPATCHER", fmt.Sprintf("FATAL: Ne mogu inicijalizirati mozak: %v", err))
		return
	}

	style.SystemLog("DISPATCHER", "Sustav za obradu poruka aktivan.")
	monitor.AddActivityLog("Sustav Valter (Daemon) aktiviran.")

	// Glavna petlja (Ticker 10s)
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		processChannels(brain)
	}
}

func processChannels(brain *Brain) {
	// 1. Pronađi direktora
	directorFolder := ""
	entries, err := os.ReadDir("05_LJUDI")
	if err != nil || len(entries) == 0 {
		return 
	}
	
	for _, entry := range entries {
		if entry.IsDir() {
			directorFolder = entry.Name()
			break
		}
	}

	// 2. Provjeri KANAL_UPRAVA.md
	channelPath := filepath.Join("05_LJUDI", directorFolder, "KOMUNIKACIJA", "KANAL_UPRAVA.md")
	
	status, err := comms.CheckChannelState(channelPath)
	if err != nil {
		style.SystemLog("DISPATCHER", fmt.Sprintf("Greška pri čitanju kanala: %v", err))
		return
	}

	// 3. Ako je čovjek odgovorio, reagiraj!
	if status == comms.StatusHumanReplied {
		style.SystemLog("DISPATCHER", "Detektiran odgovor direktora. Obrađujem...")
		monitor.AddActivityLog(fmt.Sprintf("Direktor (%s) je poslao nalog.", formatName(directorFolder)))
		
		// Pročitaj što je direktor napisao
		userReply, err := tools.ReadLastMessageContent(channelPath)
		if err != nil {
			style.SystemLog("DISPATCHER", fmt.Sprintf("Greška pri čitanju odgovora: %v", err))
			return
		}

		// --- DIJETA TOKENA: Učitavamo samo stablo, ne sadržaj ---
		fileTree, _ := tools.GetDirectoryTree(".")

		// Pripremi Prompt
		systemPrompt := agents.GetDirectorSystemPrompt(brain.Config.Identity.CompanyName)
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
2. Ako ti trebaju detalji iz neke datoteke (npr. sadržaj prošlog izvještaja), KORISTI ALAT 'read_file'. Ne pogađaj sadržaj.
3. Ako trebaš izvršiti složenu radnju, pozovi alate (write_file, run_shell, sazovi_kolegij).
4. Napiši povratnu poruku koja će biti zapisana u datoteku.
`, systemPrompt, userReply, fileTree)

		// Razmišljanje
		monitor.AddActivityLog("Branimir: Analiza naloga u tijeku...")
		aiResponse, err := brain.Think(fullPrompt, "Obradi odgovor i izvrši potrebne radnje.", fileTree)
		
		// --- SAFETY BLOCK ---
		if err != nil {
			style.SystemLog("DISPATCHER", fmt.Sprintf("AI Greška: %v", err))
			monitor.AddActivityLog("Branimir: Gubitak veze s centralom (Greška).")
			
			if strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "Quota exceeded") {
				style.SystemLog("DISPATCHER", "KRITIČNO: Dosegnut limit API-ja. Hlađenje sustava 60 sekundi...")
				monitor.AddActivityLog("Sustav: Prisilno hlađenje (Quota Exceeded). Pauza 60s.")
				time.Sleep(60 * time.Second)
			}
			return
		}
		// --------------------

		// Zapiši odgovor u kanal
		err = tools.AppendMessageToChannel(
			channelPath,
			"Drug Branimir",
			"Uprava",
			formatName(directorFolder),
			"Re: Odgovor na upit", 
			aiResponse,
		)

		if err != nil {
			style.SystemLog("DISPATCHER", fmt.Sprintf("Greška pri zapisu odgovora: %v", err))
		} else {
			style.SystemLog("DISPATCHER", "Odgovor zapisan u kanal.")
			monitor.AddActivityLog("Branimir: Odgovor/Izvještaj dostavljen direktoru.")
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
