package genesis

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// FolderStructure definira hijerarhiju direktorija koju Valter gradi
var FolderStructure = []string{
	"00_SUSTAV/CACHE", "00_SUSTAV/LOGOVI", "00_SUSTAV/AGENTI",
	"01_UPRAVA/STRATEGIJA", "01_UPRAVA/ODLUKE", "01_UPRAVA/TASK_LISTE",
	"02_FINANCIJE/ULAZNI_RACUNI", "02_FINANCIJE/IZLAZNI_RACUNI", "02_FINANCIJE/PLACE",
	"03_KOMUNIKACIJA/INBOX", "03_KOMUNIKACIJA/OUTBOX", "03_KOMUNIKACIJA/MARKETING",
	"04_TEHNIKA/DEV", "04_TEHNIKA/QA", "04_TEHNIKA/OPS", "04_TEHNIKA/TASK_LISTE",
	"05_LJUDI",
	"99_ZNANJE/PROCEDURE",
}

const DefaultValterIgnore = `# VALTER IGNORE LISTA
.git
.DS_Store
.vscode
.idea
.env
valter
valter.exe
bin/
build/
dist/
node_modules/
vendor/
go.sum
go.work
00_SUSTAV/CACHE/
*.log
`

var DefaultFiles = map[string]string{
	".valterignore":               DefaultValterIgnore,
	"01_UPRAVA/DNEVNI_BRIFING.md": "# DNEVNI IZVJEŠTAJ RUKOVODITELJA\nStatus: Čekanje inicijalizacije...",
}

// InitializeSystem pokreće interaktivni proces stvaranja svijeta
func InitializeSystem(companyName string) error {
	style.Header("POKRETANJE PROTOKOLA 'GENESIS'")

	if _, err := os.Stat("00_SUSTAV/CONFIG.yaml"); err == nil {
		style.Typewriter(style.ValterYellow, ">> UPOZORENJE: Detektiran postojeći sustav!")
		fmt.Print(">> Nastavak će pregaziti konfiguraciju. Jeste li sigurni? (da/ne): ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			if strings.ToLower(strings.TrimSpace(scanner.Text())) != "da" {
				return fmt.Errorf("prekid inicijalizacije od strane korisnika")
			}
		}
	}

	style.Typewriter(style.ValterGreen, ">> Kreiranje strukture sektora...")
	for _, folder := range FolderStructure {
		os.MkdirAll(folder, 0755)
	}
	for path, content := range DefaultFiles {
		createIfNotExists(path, content)
	}

	configContent := fmt.Sprintf(`identity:
  company_name: "%s"
  system_name: "VALTER"
  version: "4.5.3"
energy:
  daily_budget: 1000
`, companyName)
	if err := os.WriteFile("00_SUSTAV/CONFIG.yaml", []byte(configContent), 0644); err != nil {
		return fmt.Errorf("greška pri zapisu CONFIG.yaml: %w", err)
	}
	style.SystemLog("WRITE", "Konfiguracija sustava zapisana.")

	style.Typewriter(style.ValterYellow, "\n>> Inicijaliram Rukovoditelja (COO)...")
	if err := HireAgent("COO"); err != nil {
		return fmt.Errorf("kritična greška pri inicijalizaciji Rukovoditelja: %w", err)
	}

	// === INTERAKTIVNA REGISTRACIJA DIREKTORA I PRVI ZADATAK ===
	scanner := bufio.NewScanner(os.Stdin)

	// 1. Unos imena Direktora
	style.Typewriter(style.ValterYellow, "\n>> Sustav zahtijeva registraciju Generalnog Direktora.")
	var directorName string
	for {
		style.Typewriter(style.ValterCyan, ">> Unesite Vaše puno Ime i Prezime:")
		style.ValterGreen.Print("UNOS > ")
		if scanner.Scan() {
			directorName = strings.TrimSpace(scanner.Text())
			if directorName != "" {
				break
			}
			style.Typewriter(style.ValterRed, "   Ime ne može biti prazno.")
		}
	}

	// 2. Kreiranje Direktorskog foldera i dosjea
	dirSlug := strings.ReplaceAll(strings.ToUpper(directorName), " ", "_")
	dirPath := filepath.Join("05_LJUDI", dirSlug)
	os.MkdirAll(filepath.Join(dirPath, "KOMUNIKACIJA"), 0755)
	dosjeContent := fmt.Sprintf(`identitet:
  ime: "%s"
  titula: "Generalni Direktor"
  ovlasti: ["SUPERUSER"]
`, directorName)
	os.WriteFile(filepath.Join(dirPath, "DOSJE.yaml"), []byte(dosjeContent), 0644)
	style.Typewriter(style.ValterGreen, fmt.Sprintf(">> Direktor '%s' uspješno registriran.", directorName))

	// 3. Unos prvog zadatka
	style.Typewriter(style.ValterYellow, "\n>> Koji je prvi zadatak za Rukovoditelja (COO)?")
	var initialTask string
	for {
		style.Typewriter(style.ValterCyan, ">> Opišite početni cilj tvrtke:")
		style.ValterGreen.Print("UNOS > ")
		if scanner.Scan() {
			initialTask = strings.TrimSpace(scanner.Text())
			if initialTask != "" {
				break
			}
		}
	}

	// 4. Kreiranje KANAL_UPRAVA.md s prvim zadatkom
	kanalUpravaPath := filepath.Join(dirPath, "KOMUNIKACIJA", "KANAL_UPRAVA.md")
	initialMsg := fmt.Sprintf(`---
DATUM: %s
POŠILJATELJ: %s (Generalni Direktor)
PRIMATELJ: Drug Branimir (COO)
PREDMET: Inicijalni radni nalog

%s

ODGOVOR (Drug Branimir): 
`, time.Now().Format("02.01.2006 15:04"), directorName, initialTask)
	os.WriteFile(kanalUpravaPath, []byte(initialMsg), 0644)
	style.SystemLog("WRITE", fmt.Sprintf("Prvi zadatak zapisan u: %s", kanalUpravaPath))

	style.Typewriter(style.ValterCyan, "\n>> SUSTAV JE POTPUNO KONFIGURIRAN I SPREMAN.")
	style.Typewriter(style.ValterFaint, ">> Pokrenite 'valter aktiviraj' za ulazak u Komandni Most.")
	style.Typewriter(style.ValterCyan, ">> SMRT FAŠIZMU, SLOBODA NARODU.")

	return nil
}

func createIfNotExists(path string, content string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		os.WriteFile(path, []byte(content), 0644)
	}
}
