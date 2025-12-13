package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/agents"
	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/genesis"
	"github.com/Eris-Margeta/sustav-valter/internal/kernel"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
)

func main() {
	// Definiranje CLI flagova
	initCmd := flag.NewFlagSet("init", flag.ExitOnError)

	if len(os.Args) < 2 {
		printWelcome()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "init":
		// Parsiranje init komande
		initCmd.Parse(os.Args[2:])
		args := initCmd.Args()

		companyName := "TEJL d.o.o." // Default
		if len(args) > 0 {
			companyName = args[0]
		}

		runGenesis(companyName)

	case "status":
		runStatus()

	case "consult":
		runConsultation()

	default:
		style.Typewriter(style.ValterRed, ">> NEPOZNATA KOMANDA. PREKID PROTOKOLA.")
		fmt.Println("Dostupne komande: init [ime_tvrtke], status, consult")
		os.Exit(1)
	}
}

func runGenesis(name string) {
	if err := genesis.InitializeSystem(name); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KRITIČNA GREŠKA: %v", err))
		os.Exit(1)
	}
}

func runStatus() {
	style.Header("STATUS SUSTAVA")

	// Pokušaj učitati konfiguraciju iz trenutnog direktorija
	cfg, err := config.LoadConfig()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> GREŠKA PRI UČITAVANJU: %v", err))
		style.Typewriter(style.ValterYellow, "   (Jeste li u korijenskom direktoriju tvrtke?)")
		os.Exit(1)
	}

	style.Typewriter(style.ValterGreen, ">> Konfiguracija uspješno učitana.")
	fmt.Printf("   Organizacija:   %s\n", cfg.Identity.CompanyName)
	fmt.Printf("   Sustav:         %s (%s)\n", cfg.Identity.SystemName, cfg.Identity.Version)
	fmt.Printf("   Dnevni budžet:  %.2f EUR\n", cfg.Limits.DailyBudget)

	fmt.Println()
	style.Typewriter(style.ValterFaint, "--- AI PARAMETRI (ENV) ---")
	fmt.Printf("   Provider:       %s\n", cfg.AI.Provider)
	fmt.Printf("   Model:          %s\n", cfg.AI.Model)
	fmt.Printf("   Max RPM:        %d (Interval + 15s buffer)\n", cfg.AI.RPM)

	fmt.Println()
	style.Typewriter(style.ValterFaint, "--- PROVJERA VEZA ---")

	if cfg.AI.Keys.Gemini != "" {
		style.Typewriter(style.ValterCyan, "   [✓] GEMINI UPLINK:     AKTIVAN")
	} else {
		style.Typewriter(style.ValterRed, "   [X] GEMINI UPLINK:     PREKINUT (Provjeri .zshrc)")
	}

	if cfg.AI.Keys.OpenRouter != "" {
		style.Typewriter(style.ValterCyan, "   [✓] OPENROUTER UPLINK: AKTIVAN")
	} else {
		style.Typewriter(style.ValterYellow, "   [!] OPENROUTER UPLINK: NIJE DETEKTIRAN")
	}

	fmt.Println()
	style.Typewriter(style.ValterFaint, "Sustav je spreman za operativni rad.")
}

func runConsultation() {
	// 1. Inicijalizacija Mozga
	brain, err := kernel.InitializeBrain()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf(">> KERNEL PANIC: %v", err))
		os.Exit(1)
	}

	style.Header("UREDI UPRAVE - OTVORENA LINIJA")
	style.Typewriter(style.ValterGreen, fmt.Sprintf(">> Rukovoditelj %s je prisutan.", brain.Config.Identity.SystemName))
	style.Typewriter(style.ValterFaint, ">> (Upiši 'exit' za izlaz)")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		style.ValterCyan.Print("KORISNIK > ")
		if !scanner.Scan() {
			break
		}
		userInput := scanner.Text()

		if strings.ToLower(userInput) == "exit" {
			style.Typewriter(style.ValterGreen, ">> Odjava uspješna. Nastavak redovnih aktivnosti.")
			break
		}

		// 2. Skeniranje Konteksta
		style.SystemLog("DCTX", "Skeniranje dokumentacije...")
		contextData, version, _, err := tools.RunDctxAndGetContext(".")
		if err != nil {
			style.Typewriter(style.ValterRed, fmt.Sprintf(">> GREŠKA PRI SKENIRANJU: %v", err))
			continue
		}
		style.SystemLog("DCTX", fmt.Sprintf("Verzija stanja: %s", version))

		// 3. Razmišljanje
		systemPrompt := agents.GetDirectorSystemPrompt(brain.Config.Identity.CompanyName)

		answer, err := brain.Think(systemPrompt, userInput, contextData)
		if err != nil {
			style.Typewriter(style.ValterRed, fmt.Sprintf(">> SISTEMSKA GREŠKA: %v", err))
			continue
		}

		// 4. Odgovor
		fmt.Println()
		style.ValterYellow.Println("RUKOVODITELJ:")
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
	style.Typewriter(style.ValterFaint, "Verzija: 1.0.0-ALPHA")
	style.Typewriter(style.ValterFaint, "Arhitekt: Drug Eris")
	fmt.Println()
	style.Typewriter(style.ValterGreen, "Upišite 'valter init \"Ime Tvrtke\"' za početak operacije.")
}
