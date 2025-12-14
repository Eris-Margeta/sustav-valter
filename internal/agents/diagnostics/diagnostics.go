package diagnostics

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/config"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func RunSelfCheck() {
	style.Header("DIJAGNOSTIKA SUSTAVA (SELF-CHECK)")

	// 1. UČITAVANJE KONFIGURACIJE
	style.Typewriter(style.ValterYellow, ">> 1. PROVJERA KONFIGURACIJE...")
	cfg, err := config.LoadConfig()
	if err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf("[FAIL] Ne mogu učitati config: %v", err))
		fmt.Println("Savjet: Jeste li pokrenuli 'valter pokreni'?")
		return
	}
	fmt.Printf("   [OK] Config učitan (Tvrtka: %s)\n", cfg.Identity.CompanyName)

	// 2. PROVJERA KLJUČEVA (ENV)
	style.Typewriter(style.ValterYellow, "\n>> 2. PROVJERA DOZVOLA (API KEYS)...")
	
	missing := false
	
	// Gemini
	if cfg.AI.Keys.Gemini == "" {
		style.Typewriter(style.ValterRed, "   [FAIL] GEMINI_API_KEY nedostaje!")
		missing = true
	} else {
		fmt.Printf("   [OK] GEMINI_API_KEY prisutan (len: %d)\n", len(cfg.AI.Keys.Gemini))
	}

	// Search
	if cfg.AI.Keys.GoogleSearchKey == "" {
		style.Typewriter(style.ValterRed, "   [FAIL] VALTER_SEARCH_KEY nedostaje!")
		missing = true
	} else {
		fmt.Printf("   [OK] VALTER_SEARCH_KEY prisutan (len: %d)\n", len(cfg.AI.Keys.GoogleSearchKey))
	}

	if cfg.AI.Keys.GoogleSearchCX == "" {
		style.Typewriter(style.ValterRed, "   [FAIL] VALTER_SEARCH_CX nedostaje!")
		missing = true
	} else {
		fmt.Printf("   [OK] VALTER_SEARCH_CX prisutan (ID: %s)\n", cfg.AI.Keys.GoogleSearchCX)
	}

	if missing {
		style.Typewriter(style.ValterRed, "\n>> KRITIČNO: Nedostaju ključevi. Sustav ne može raditi.")
		fmt.Println("Postavite ih u .zshrc/.bashrc i pokrenite 'source .zshrc'.")
		return
	}

	// 3. TESTIRANJE "VIDA" (SEARCH API)
	style.Typewriter(style.ValterYellow, "\n>> 3. TESTIRANJE OPTIKE (GOOGLE SEARCH)...")
	if err := testSearch(cfg.AI.Keys.GoogleSearchKey, cfg.AI.Keys.GoogleSearchCX); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf("   [FAIL] Greška pri pretraživanju: %v", err))
		fmt.Println("   Mogući uzroci: Krivi API Key, krivi CX ID, ili nije omogućen 'Custom Search API' u Google Cloud konzoli.")
	} else {
		style.Typewriter(style.ValterGreen, "   [OK] Google Search API odgovara ispravno (Status 200).")
	}

	// 4. TESTIRANJE "MOZGA" (GEMINI API)
	style.Typewriter(style.ValterYellow, "\n>> 4. TESTIRANJE KOGNICIJE (GEMINI AI)...")
	if err := testGemini(cfg.AI.Keys.Gemini, cfg.AI.Model); err != nil {
		style.Typewriter(style.ValterRed, fmt.Sprintf("   [FAIL] Greška pri spajanju na mozak: %v", err))
	} else {
		style.Typewriter(style.ValterGreen, "   [OK] Gemini AI odgovara na ping.")
	}

	fmt.Println()
	style.Typewriter(style.ValterCyan, ">> DIJAGNOSTIKA ZAVRŠENA.")
}

func testSearch(apiKey, cx string) error {
	endpoint := "https://www.googleapis.com/customsearch/v1"
	params := url.Values{}
	params.Add("key", apiKey)
	params.Add("cx", cx)
	params.Add("q", "valter test ping") // Minimalan upit
	params.Add("num", "1")

	resp, err := http.Get(endpoint + "?" + params.Encode())
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("API vratio status kod: %d (Provjeri kvote i billing)", resp.StatusCode)
	}
	return nil
}

func testGemini(apiKey, modelName string) error {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return err
	}
	defer client.Close()

	model := client.GenerativeModel(modelName)
	resp, err := model.GenerateContent(ctx, genai.Text("Ovo je tehnički ping. Odgovori samo sa 'PONG'."))
	if err != nil {
		return err
	}

	if len(resp.Candidates) == 0 {
		return fmt.Errorf("nema odgovora od modela")
	}
	return nil
}
