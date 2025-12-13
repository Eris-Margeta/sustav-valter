package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/tui"
	"github.com/Eris-Margeta/sustav-valter/internal/agents"
	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/genesis"
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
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

	case "aktiviraj": // NOVO: Daemon mode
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
	// Brišemo stari placeholder
	// Pokrećemo TUI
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
	
	// Ovdje ćemo kasnije čitati pravi status iz 00_SUSTAV/STATUS.json
	fmt.Println()
	style.Typewriter(style.ValterFaint, "--- STATUSI AGENATA (PREGLED) ---")
	fmt.Println("   [ZELENO] BRANIMIR (Uprava):   Spreman.")
	fmt.Println("   [SIVO]   MILKA (Financije):   Neaktivna.")
	fmt.Println("   [SIVO]   INŽENJER (Tehnika):  Neaktivan.")
}

func runMeeting() {
	// 1. Inicijalizacija Mozga
	brain, err := kernel.InitializeBrain()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KERNEL PANIC: %v", err))
		os.Exit(1)
	}

	style.Header("UREDI UPRAVE - SASTANAK S DIREKTOROM")
	style.Typewriter(style.ValterYellow, ">> Prisutan: Drug Branimir (Rukovoditelj)")
	style.Typewriter(style.ValterFaint, ">> (Ovo je sinkroni kanal za strateške odluke. Upiši 'exit' za kraj)")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		style.ValterCyan.Print("DIREKTOR > ")
		if !scanner.Scan() {
			break
		}
		userInput := scanner.Text()

		if strings.ToLower(userInput) == "exit" {
			style.Typewriter(style.ValterGreen, ">> Sastanak zaključen. Bilješka arhivirana.")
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
