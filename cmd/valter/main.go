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
	"github.com/Eris-Margeta/sustav-valter/internal/diagnostics"
	"github.com/Eris-Margeta/sustav-valter/internal/genesis"
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/monitor" // Import monitora
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/tui"
	"github.com/Eris-Margeta/sustav-valter/internal/web"
)

func main() {
	initCmd := flag.NewFlagSet("pokreni", flag.ExitOnError)

	if len(os.Args) < 2 {
		printWelcome()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "pokreni":
		initCmd.Parse(os.Args[2:])
		args := initCmd.Args()
		companyName := "TEJL d.o.o."
		if len(args) > 0 {
			companyName = args[0]
		}
		runGenesis(companyName)

	case "aktiviraj":
		runDaemon()

	case "status":
		runStatus()

	case "sastanak":
		runMeeting()

	case "dokumentacija":
		web.StartServer()

	case "zaposli":
		if len(os.Args) < 3 {
			style.Typewriter(style.ValterYellow, ">> KORIŠTENJE: valter zaposli \"ID_ULOGE\"")
			fmt.Println("   Primjeri iz kataloga: KNJIGOVODA, MARKETING_DIREKTOR, PRODAJA, DEV_BACKEND")
			fmt.Println("   Primjer: valter zaposli KNJIGOVODA")
			os.Exit(1)
		}
		roleID := os.Args[2]
		
		if err := genesis.HireAgent(roleID); err != nil {
			style.Typewriter(style.ValterRed, fmt.Sprintf(">> GREŠKA PRI ZAPOŠLJAVANJU: %v", err))
			os.Exit(1)
		}

	case "test":
		diagnostics.RunSelfCheck()

	default:
		style.Typewriter(style.ValterRed, ">> NEPOZNATA KOMANDA. PREKID PROTOKOLA.")
		fmt.Println("Dostupne komande: pokreni [ime], aktiviraj, status, sastanak, dokumentacija, zaposli, test")
		os.Exit(1)
	}
}

func runGenesis(name string) {
	if err := genesis.InitializeSystem(name); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KRITIČNA GREŠKA: %v", err))
		os.Exit(1)
	}
}

func runDaemon() {
	// 1. Inicijalizacija Loggera (Bitno za perzistenciju)
	if err := monitor.InitLogger(); err != nil {
		// Samo upozorenje, ne prekidamo rad (možda nema write permissions)
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> LOG ERROR: %v", err))
	}

	// 2. Start Dispečera (Mozak)
	go kernel.StartDispatcher()

	// 3. Start TUI (Tijelo)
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
	brain, err := kernel.InitializeBrain()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KERNEL PANIC: %v", err))
		os.Exit(1)
	}

	entries, _ := os.ReadDir("05_LJUDI")
	firstMeeting := len(entries) == 0

	style.Header("UREDI UPRAVE - SASTANAK S DIREKTOROM")
	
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
			
			dirSlug := strings.ReplaceAll(strings.ToUpper(directorName), " ", "_")
			dirPath := filepath.Join("05_LJUDI", dirSlug)
			
			if err := os.MkdirAll(filepath.Join(dirPath, "KOMUNIKACIJA"), 0755); err != nil {
				style.Typewriter(style.ValterRed, fmt.Sprintf("Greška pri kreiranju ureda: %v", err))
				return
			}
			
			dosjeContent := fmt.Sprintf(`identitet:
  ime: "%s"
  titula: "Generalni Direktor"
  ovlasti: ["SUPERUSER", "FINANCIJE", "ZAPOSLJAVANJE"]
povijest:
  - datum: "%s"
    dogadaj: "Preuzimanje dužnosti"
`, directorName, time.Now().Format("02.01.2006"))
			
			os.WriteFile(filepath.Join(dirPath, "DOSJE.yaml"), []byte(dosjeContent), 0644)
			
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
	style.Typewriter(style.ValterFaint, "Verzija: 2.1.0-DAEMON")
	fmt.Println()
	style.Typewriter(style.ValterGreen, "Komande:")
	fmt.Println("  valter pokreni [ime]      -> Inicijalizacija tvrtke")
	fmt.Println("  valter aktiviraj          -> Pokretanje autonomnog rada (Daemon)")
	fmt.Println("  valter sastanak           -> Razgovor s Upravom")
	fmt.Println("  valter status             -> Brzi pregled stanja")
	fmt.Println("  valter dokumentacija      -> Web Arhiv Znanja")
	fmt.Println("  valter zaposli [uloga]    -> Kreiranje novog agenta (npr. KNJIGOVODA)")
	fmt.Println("  valter test               -> Dijagnostika sustava")
}
