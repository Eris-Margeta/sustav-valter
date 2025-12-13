package genesis

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// FolderStructure definira hijerarhiju direktorija koju Valter gradi
var FolderStructure = []string{
	"00_SUSTAV/CACHE",  // Za dctx stanje
	"00_SUSTAV/LOGOVI",
	"00_SUSTAV/AGENTI", // Privatni prostori agenata
	"01_UPRAVA/STRATEGIJA",
	"01_UPRAVA/ODLUKE",
	"02_FINANCIJE/ULAZNI_RACUNI",
	"02_FINANCIJE/IZLAZNI_RACUNI",
	"02_FINANCIJE/PLACE/MATICNA_KNJIGA",
	"02_FINANCIJE/PLACE/ISPLATNE_LISTE",
	"02_FINANCIJE/POREZNA_UPRAVA",
	"02_FINANCIJE/IZVJESTAJI",
	"03_KOMUNIKACIJA/INBOX",
	"03_KOMUNIKACIJA/OUTBOX",
	"03_KOMUNIKACIJA/ARHIVA",
	"04_TEHNIKA/WEB_SRC",
	"04_TEHNIKA/ANALITIKA",
	"04_TEHNIKA/TASK_LISTE",
	"05_LJUDI", // Sektor za ljudske zaposlenike
	"98_PROTOKOL/ZA_ODOBRENJE",
	"98_PROTOKOL/INTERNI_NALOZI",
	"99_ZNANJE/HR_ZAKONI",
	"99_ZNANJE/PROCEDURE",
}

// DefaultValterIgnore sadrži pravila za ignoriranje datoteka
const DefaultValterIgnore = `# VALTER IGNORE LISTA
# Datoteke i mape koje sustav ne šalje u AI kontekst radi štednje tokena.

# --- Sistemsko ---
.git
.DS_Store
.vscode
.idea
.env

# --- Build & Binaries ---
valter
valter.exe
bin/
build/
dist/
node_modules/
vendor/

# --- Go Specific ---
go.sum
go.work

# --- Valter Internals ---
00_SUSTAV/CACHE/
*.log
`

// DefaultFiles definira datoteke koje se moraju stvoriti s defaultnim sadržajem
var DefaultFiles = map[string]string{
	".valterignore":               DefaultValterIgnore,
	"01_UPRAVA/DNEVNI_BRIFING.md": "# DNEVNI IZVJEŠTAJ RUKOVODITELJA\nStatus: Čekanje inicijalizacije...",
	"04_TEHNIKA/DNS_CONFIG.txt":   "# EVIDENCIJA DNS ZAPISA\n# Format: DOMENA | TYPE | VALUE | TTL",
	"99_ZNANJE/HR_ZAKONI/FISKALNI_PARAMETRI.md": `# FISKALNI PARAMETRI REPUBLIKE HRVATSKE (2025)
- PDV: 25%
- Porez na dobit: 10%
- Mirovinsko (I+II): 20%
- Zdravstveno: 16.5%
NAPOMENA ZA AI: Koristi isključivo ove parametre za izračune.`,
}

// InitializeSystem pokreće proces stvaranja svijeta
func InitializeSystem(companyName string) error {
	style.Header("POKRETANJE PROTOKOLA 'GENESIS'")

	// PROVJERA POSTOJANJA
	if _, err := os.Stat("00_SUSTAV/CONFIG.yaml"); err == nil {
		style.Typewriter(style.ValterYellow, ">> UPOZORENJE: Detektiran postojeći sustav!")
		style.Typewriter(style.ValterRed, ">> Ponovna inicijalizacija može pregaziti konfiguracijske datoteke.")
		fmt.Print(">> Jeste li sigurni da želite nastaviti? (da/ne): ")
		
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			response := strings.ToLower(strings.TrimSpace(scanner.Text()))
			if response != "da" {
				return fmt.Errorf("prekid inicijalizacije od strane korisnika")
			}
		}
	}

	style.Typewriter(style.ValterGreen, ">> Provjera integriteta sektora...")

	// 1. Kreiranje direktorija
	for _, folder := range FolderStructure {
		if err := os.MkdirAll(folder, 0755); err != nil {
			return fmt.Errorf("kritična greška pri kreiranju sektora %s: %w", folder, err)
		}
		style.SystemLog("FS", fmt.Sprintf("Sektor aktiviran: %s", folder))
	}

	// 2. Kreiranje defaultnih datoteka
	for path, content := range DefaultFiles {
		if err := createIfNotExists(path, content); err != nil {
			return err
		}
	}

	// 3. Kreiranje CONFIG.yaml s imenom tvrtke
	configContent := fmt.Sprintf(`identity:
  company_name: "%s"
  system_name: "VALTER"
  version: "2.0.0-DAEMON"

limits:
  daily_budget: 5.0
`, companyName)

	// Config uvijek pregazimo ako je korisnik rekao DA
	if err := os.WriteFile("00_SUSTAV/CONFIG.yaml", []byte(configContent), 0644); err != nil {
		return fmt.Errorf("greška pri zapisu CONFIG.yaml: %w", err)
	}
	style.SystemLog("WRITE", "Konfiguracija zapisana: 00_SUSTAV/CONFIG.yaml")

	style.Typewriter(style.ValterCyan, "\n>> SUSTAV USPJEŠNO INICIJALIZIRAN.")
	style.Typewriter(style.ValterCyan, ">> SMRT FAŠIZMU, SLOBODA NARODU.")

	return nil
}

func createIfNotExists(path string, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Ako postoji, ne diraj (osim configa kojeg rješavamo posebno)
	if _, err := os.Stat(path); err == nil {
		style.SystemLog("SKIP", fmt.Sprintf("Datoteka postoji: %s", path))
		return nil
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("greška pri zapisu %s: %w", path, err)
	}
	style.SystemLog("WRITE", fmt.Sprintf("Datoteka kreirana: %s", path))
	return nil
}
