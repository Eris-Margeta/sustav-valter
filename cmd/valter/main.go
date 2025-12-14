package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/agents"
	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/genesis"
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/tui"
)

func main() {
	// Definiranje CLI flagova
	initCmd := flag.NewFlagSet("pokreni", flag.ExitOnError)

	if len(os.Args) < 2 {
		printWelcome()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "pokreni": // Bivši 'init'
		initCmd.Parse(os.Args[2:])
		args := initCmd.Args()
		companyName := "TEJL d.o.o." // Default
		if len(args) > 0 {
			companyName = args[0]
		}
		runGenesis(companyName)

	case "aktiviraj": // NOVO: Daemon mode (TUI)
		runDaemon()

	case "status": // Ažurirani status
		runStatus()

	case "sastanak": // Bivši 'consult'
		runMeeting()

	default:
		style.Typewriter(style.ValterRed, ">> NEPOZNATA KOMANDA. PREKID PROTOKOLA.")
		fmt.Println("Dostupne komande: pokreni [ime], aktiviraj, status, sastanak")
		os.Exit(1)
	}
}

func runGenesis(name string) {
	if err := genesis.InitializeSystem(name); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KRITIČNA GREŠKA: %v", err))
		os.Exit(1)
	}
}

// runDaemon pokreće "Always-On" mod s TUI sučeljem
func runDaemon() {

	// 1. Pokrećemo Dispečera u pozadini (Goroutine)
  // On će vrtiti petlju i provjeravati poruke dok TUI crta sučelje
  go kernel.StartDispatcher()
	// 2. Pokrećemo TUI
	if err := tui.Start(); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> FATAL ERROR U TUI SUSTAVU: %v", err))
		os.Exit(1)
	}
}

func runStatus() {
	style.Header("STATUS SUSTAVA")

	cfg, err := config.LoadConfig()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> GREŠKA: %v", err))
		os.Exit(1)
	}

	style.Typewriter(style.ValterGreen, ">> Konfiguracija ispravna.")
	fmt.Printf("   Organizacija:   %s\n", cfg.Identity.CompanyName)
	fmt.Printf("   Sustav:         %s\n", cfg.Identity.SystemName)
	
	fmt.Println()
	style.Typewriter(style.ValterFaint, "Za detaljni pregled u realnom vremenu pokrenite: 'valter aktiviraj'")
}

func runMeeting() {
	// 1. Inicijalizacija Mozga
	brain, err := kernel.InitializeBrain()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KERNEL PANIC: %v", err))
		os.Exit(1)
	}

	// 2. PROVJERA: Postoji li direktor?
	entries, _ := os.ReadDir("05_LJUDI")
	firstMeeting := len(entries) == 0

	style.Header("UREDI UPRAVE - SASTANAK S DIREKTOROM")
	
	// LOGIKA INICIJALNOG SASTANKA (GENESIS)
	if firstMeeting {
		style.Typewriter(style.ValterYellow, ">> BRANIMIR: Dobar dan. Vidim da nismo službeno upoznati.")
		style.Typewriter(style.ValterYellow, ">> BRANIMIR: Sustav zahtijeva registraciju Generalnog Direktora.")
		style.Typewriter(style.ValterCyan, ">> Unesite Vaše puno Ime i Prezime za kreiranje dosjea:")
		
		scanner := bufio.NewScanner(os.Stdin)
		style.ValterGreen.Print("UNOS > ")
		if scanner.Scan() {
			directorName := strings.TrimSpace(scanner.Text())
			if directorName == "" {
				fmt.Println("Prekid.")
				return
			}
			
			// KREIRANJE FOLDERA DIREKTORA
			dirSlug := strings.ReplaceAll(strings.ToUpper(directorName), " ", "_")
			dirPath := filepath.Join("05_LJUDI", dirSlug)
			
			// Kreiramo strukturu
			if err := os.MkdirAll(filepath.Join(dirPath, "KOMUNIKACIJA"), 0755); err != nil {
				style.Typewriter(style.ValterRed, fmt.Sprintf("Greška pri kreiranju ureda: %v", err))
				return
			}
			
			// Kreiramo DOSJE.yaml
			dosjeContent := fmt.Sprintf(`identitet:
  ime: "%s"
  titula: "Generalni Direktor"
  ovlasti: ["SUPERUSER", "FINANCIJE", "ZAPOSLJAVANJE"]
povijest:
  - datum: "%s"
    dogadaj: "Preuzimanje dužnosti"
`, directorName, time.Now().Format("02.01.2006"))
			
			os.WriteFile(filepath.Join(dirPath, "DOSJE.yaml"), []byte(dosjeContent), 0644)
			
			// Kreiramo Kanal Uprave
			initialMsg := fmt.Sprintf(`---
DATUM: %s
POŠILJATELJ: Drug Branimir (Uprava)
PRIMATELJ: %s (Direktor)
PREDMET: Dobrodošlica i preuzimanje dužnosti

Druže Direktore, čast mi je.
Vaš ured je postavljen. Dosje je kreiran.
Sustav V.A.L.T.E.R. je spreman za Vaše strateške naredbe.

Molim Vas, dajte nam prve smjernice: Koja je trenutna glavna misija naše tvrtke?

ODGOVOR (%s): 
`, time.Now().Format("02.01.2006 15:04"), directorName, directorName)

			os.WriteFile(filepath.Join(dirPath, "KOMUNIKACIJA", "KANAL_UPRAVA.md"), []byte(initialMsg), 0644)

			style.Typewriter(style.ValterGreen, fmt.Sprintf("\n>> Registracija uspješna. Ured: %s", dirPath))
			style.Typewriter(style.ValterGreen, ">> Branimir je ostavio prvu poruku u KANAL_UPRAVA.md.")
			style.Typewriter(style.ValterFaint, ">> (Sada nastavljamo sastanak...)")
		}
	} else {
		style.Typewriter(style.ValterYellow, ">> Prisutan: Drug Branimir (Rukovoditelj)")
	}

	style.Typewriter(style.ValterFaint, ">> (Ovo je sinkroni kanal. Upiši 'exit' za kraj)")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		style.ValterCyan.Print("DIREKTOR > ")
		if !scanner.Scan() {
			break
		}
		userInput := scanner.Text()

		if strings.ToLower(userInput) == "exit" {
			style.Typewriter(style.ValterGreen, ">> Sastanak zaključen.")
			break
		}

		style.SystemLog("DCTX", "Ažuriranje konteksta...")
		contextData, _, _, err := tools.RunDctxAndGetContext(".")
		if err != nil {
			style.Typewriter(style.ValterRed, fmt.Sprintf(">> GREŠKA: %v", err))
			continue
		}

		// Specifičan prompt za sastanak uživo
		systemPrompt := agents.GetDirectorSystemPrompt(brain.Config.Identity.CompanyName) + 
			"\nKONTEKST: Nalaziš se na sastanku uživo s Direktorom. Budi kratak, precizan i strateški orijentiran."

		answer, err := brain.Think(systemPrompt, userInput, contextData)
		if err != nil {
			style.Typewriter(style.ValterRed, fmt.Sprintf(">> SISTEMSKA GREŠKA: %v", err))
			continue
		}

		fmt.Println()
		style.ValterYellow.Println("BRANIMIR:")
		if len(answer) > 500 {
			fmt.Println(answer)
		} else {
			style.Typewriter(style.ValterGreen, answer)
		}
		fmt.Println()
	}
}

func printWelcome() {
	style.Header("SUSTAV V.A.L.T.E.R.")
	style.Typewriter(style.ValterCyan, "Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj")
	fmt.Println()
	style.Typewriter(style.ValterFaint, "Verzija: 2.0.0-DAEMON")
	fmt.Println()
	style.Typewriter(style.ValterGreen, "Komande:")
	fmt.Println("  valter pokreni [ime]   -> Inicijalizacija tvrtke")
	fmt.Println("  valter aktiviraj       -> Pokretanje autonomnog rada (Daemon)")
	fmt.Println("  valter sastanak        -> Razgovor s Upravom")
	fmt.Println("  valter status          -> Brzi pregled stanja")
}
