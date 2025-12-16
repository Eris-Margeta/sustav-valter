package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/diagnostics"
	"github.com/Eris-Margeta/sustav-valter/internal/engine"
	"github.com/Eris-Margeta/sustav-valter/internal/genesis"
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/tui"
	"github.com/Eris-Margeta/sustav-valter/internal/web"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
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
			fmt.Println("   Primjeri: CTO, COO, PROJECT_MANAGER, DEV_BACKEND, QA_ENGINEER")
			os.Exit(1)
		}
		roleID := os.Args[2]
		if err := genesis.HireAgent(roleID); err != nil {
			style.Typewriter(style.ValterRed, fmt.Sprintf(">> GREŠKA PRI ZAPOŠLJAVANJU: %v", err))
			os.Exit(1)
		}

	case "test-stari":
		diagnostics.RunSelfCheck()

	// NOVO: Komanda za kreiranje testnog okruženja
	case "test":
		runTestSetup()

	default:
		style.Typewriter(style.ValterRed, ">> NEPOZNATA KOMANDA.")
		printWelcome()
		os.Exit(1)
	}
}

func runGenesis(name string) {
	if err := genesis.InitializeSystem(name); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KRITIČNA GREŠKA: %v", err))
		os.Exit(1)
	}
}

// NOVO: Funkcija koja poziva logiku za testno okruženje
func runTestSetup() {
	if err := genesis.InitializeTestEnvironment(); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KRITIČNA GREŠKA PRI TESTIRANJU: %v", err))
		os.Exit(1)
	}
}

func runDaemon() {
	if err := monitor.InitLogger(); err != nil {
		fmt.Printf(">> LOG ERROR: %v\n", err)
	}
	go engine.StartGameLoop()
	if err := tui.Start(); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> TUI ERROR: %v", err))
		os.Exit(1)
	}
}

func runStatus() {
	style.Header("STATUS SUSTAVA (V4.5.4)")

	cfg, err := config.LoadConfig()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> GREŠKA: %v", err))
		os.Exit(1)
	}

	world.InitWorld(cfg)
	state := world.GetState()

	style.Typewriter(style.ValterGreen, ">> Sustav nominalan.")
	fmt.Printf("   Organizacija:   %s\n", cfg.Identity.CompanyName)
	fmt.Printf("   Faza:           %s\n", state.Phase)
	fmt.Printf("   Energija:       %d / %d AP\n", state.Energy.CurrentAP, state.Energy.MaxAP)
	fmt.Printf("   Aktivni Agenti: %d\n", len(state.Agents))
	fmt.Printf("   Zaključane Datoteke: %d\n", len(state.Locks))

	fmt.Println()
	style.Typewriter(style.ValterFaint, "Za Live prikaz pokrenite: 'valter aktiviraj'")
}

func runMeeting() {
	brain, err := kernel.InitializeBrain()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KERNEL PANIC: %v", err))
		os.Exit(1)
	}

	entries, _ := os.ReadDir("05_LJUDI")
	firstMeeting := len(entries) == 0

	style.Header("UREDI UPRAVE - SASTANAK S RUKOVODITELJEM")

	if firstMeeting {
		registerDirector()
	} else {
		style.Typewriter(style.ValterYellow, ">> Prisutan: Drug Branimir (Rukovoditelj)")
	}

	style.Typewriter(style.ValterFaint, ">> (Chat mod aktiviran. Upiši 'exit' za kraj)")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		style.ValterCyan.Print("DIREKTOR > ")
		if !scanner.Scan() {
			break
		}
		userInput := scanner.Text()

		if strings.ToLower(userInput) == "exit" {
			break
		}

		contextData, _, _, _ := tools.RunDctxAndGetContext(".")

		systemPrompt := "TI SI BRANIMIR. TVOJA ZADAĆA JE IZVRŠAVATI NAREDBE DIREKTORA. BUDI KRATAK I PRECIZAN."

		answer, err := brain.Think("COO", systemPrompt, userInput, contextData)
		if err != nil {
			fmt.Printf("Greška: %v\n", err)
			continue
		}

		fmt.Println()
		style.ValterYellow.Println("BRANIMIR:")
		fmt.Println(answer)
		fmt.Println()
	}
}

func registerDirector() {
	style.Typewriter(style.ValterYellow, ">> BRANIMIR: Sustav zahtijeva registraciju Generalnog Direktora.")
	style.Typewriter(style.ValterCyan, ">> Unesite Vaše puno Ime i Prezime:")

	scanner := bufio.NewScanner(os.Stdin)
	style.ValterGreen.Print("UNOS > ")
	if scanner.Scan() {
		directorName := strings.TrimSpace(scanner.Text())
		if directorName == "" {
			return
		}

		dirSlug := strings.ReplaceAll(strings.ToUpper(directorName), " ", "_")
		dirPath := filepath.Join("05_LJUDI", dirSlug)

		os.MkdirAll(filepath.Join(dirPath, "KOMUNIKACIJA"), 0755)

		dosjeContent := fmt.Sprintf(`identitet:
  ime: "%s"
  titula: "Generalni Direktor"
  ovlasti: ["SUPERUSER"]
`, directorName)

		os.WriteFile(filepath.Join(dirPath, "DOSJE.yaml"), []byte(dosjeContent), 0644)

		initialMsg := fmt.Sprintf(`---
DATUM: %s
POŠILJATELJ: Drug Branimir
PRIMATELJ: %s
PREDMET: Dobrodošlica

Sustav je spreman. Čekam instrukcije.

ODGOVOR (%s): 
`, time.Now().Format("02.01.2006 15:04"), directorName, directorName)

		os.WriteFile(filepath.Join(dirPath, "KOMUNIKACIJA", "KANAL_UPRAVA.md"), []byte(initialMsg), 0644)

		style.Typewriter(style.ValterGreen, ">> Registracija uspješna.")
	}
}

func printWelcome() {
	style.Header("SUSTAV V.A.L.T.E.R. v4.5.4")
	style.Typewriter(style.ValterCyan, "Living Engine Architecture (Organic Collective)")
	fmt.Println()
	fmt.Println("  valter pokreni [ime tvrtke] -> Inicijalizacija sustava (interaktivno)")
	fmt.Println("  valter test                 -> Kreira 'testna-kompanija' s predefiniranim postavkama")
	fmt.Println("  valter aktiviraj            -> POKRETANJE SIMULACIJE (TUI)")
	fmt.Println("  valter sastanak             -> Chat s Rukovoditeljem")
	fmt.Println("  valter zaposli [uloga]      -> Novi agent")
	fmt.Println("  valter status               -> Pregled energije")
}
