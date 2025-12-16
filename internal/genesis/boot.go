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
	"01_UPRAVA/STRATEGIJA", "01_UPRAVA/ODLUKE", "01_UPRAVA/TASK_LISTE", "01_UPRAVA/PROJEKTI", "01_UPRAVA/HR", "01_UPRAVA/TEHNICKI_ODBOR", "01_UPRAVA/TAJNISTVO",
	"02_FINANCIJE/ULAZNI_RACUNI", "02_FINANCIJE/IZLAZNI_RACUNI", "02_FINANCIJE/PLACE",
	"03_KOMUNIKACIJA/INBOX", "03_KOMUNIKACIJA/OUTBOX", "03_KOMUNIKACIJA/MARKETING", "03_KOMUNIKACIJA/PRODAJA", "03_KOMUNIKACIJA/PR",
	"04_TEHNIKA/DEV", "04_TEHNIKA/QA", "04_TEHNIKA/OPS", "04_TEHNIKA/TASK_LISTE", "04_TEHNIKA/DIZAJN",
	"05_LJUDI",
	"99_ZNANJE/PROCEDURE",
}

const DefaultValterIgnore = `# VALTER IGNORE LISTA
.git; .DS_Store; .vscode; .idea; .env;
valter; valter.exe; bin/; build/; dist/;
node_modules/; vendor/; go.sum; go.work;
00_SUSTAV/CACHE/; *.log;
`

var DefaultFiles = map[string]string{
	".valterignore":               strings.ReplaceAll(DefaultValterIgnore, "; ", "\n"),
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

	initializeCore(companyName)

	scanner := bufio.NewScanner(os.Stdin)
	style.Typewriter(style.ValterYellow, "\n>> Sustav zahtijeva registraciju Generalnog Direktora.")
	var directorName string
	for {
		style.Typewriter(style.ValterCyan, ">> Unesite Vaše puno Ime i Prezime:")
		style.ValterGreen.Print("UNOS > ")
		if scanner.Scan() {
			directorName = strings.TrimSpace(scanner.Text())
			if directorName != "" { break }
			style.Typewriter(style.ValterRed, "   Ime ne može biti prazno.")
		}
	}

	style.Typewriter(style.ValterYellow, "\n>> Koji je prvi zadatak za Rukovoditelja (COO)?")
	var initialTask string
	for {
		style.Typewriter(style.ValterCyan, ">> Opišite početni cilj tvrtke:")
		style.ValterGreen.Print("UNOS > ")
		if scanner.Scan() {
			initialTask = strings.TrimSpace(scanner.Text())
			if initialTask != "" { break }
		}
	}

	registerDirectorAndCreateTask(directorName, initialTask)

	style.Typewriter(style.ValterCyan, "\n>> SUSTAV JE POTPUNO KONFIGURIRAN I SPREMAN.")
	style.Typewriter(style.ValterFaint, ">> Pokrenite 'valter aktiviraj' za ulazak u Komandni Most.")
	style.Typewriter(style.ValterCyan, ">> SMRT FAŠIZMU, SLOBODA NARODU.")
	return nil
}

// InitializeTestEnvironment kreira predefinirano testno okruženje
func InitializeTestEnvironment() error {
	const testDir = "testna-kompanija"
	const companyName = "TEJL d.o.o."
	const directorName = "Eris Margeta"
	const initialTask = `Dobar dan, ti si Branimir poslovođa moje tvrtke. Molim te pomozi mi osnovati tvrtku u Hrvatskoj (Rijeka, Hrvatska). Tvrtka će se zvati TEJL (tvornica elektroničkih jedinica i logike), i bavit ćemo se programiranjem. Sposobni smo raditi back end sustave, AI sustave, front end sustave ( webove, webshopove, b2b i enterprise webove te ostale web aplikacije). Pomoći ćeš mi sa zadacima oko osnivanja tvrtke. Sa točnim informacijama oko direktorske plaće te koliki su mi doprinosi i ostali troškovi tvrtke. Pomoći ćeš mi istražiti lokalno tržište i naći kakve su nam najbolje cijene da postavimo i za koje usluge. Developer mora nam napraviti web stranicu (jugoslavenski štih, web stranica za našu tvrtku nakon što nađeš usluge koje moramo raditi), marketingaš mora naći strategiju kako najbolje da dođemo do prvih poslova. Zaposli sve ljude koje smatraš da bi nam pomogli osnovati ovu vrhunsku digitalnu agenciju i doći do prvih klijenata.`

	style.Header(fmt.Sprintf("KREIRANJE TESTNOG OKRUŽENJA: %s", testDir))

	if err := os.MkdirAll(testDir, 0755); err != nil { return err }
	if err := os.Chdir(testDir); err != nil { return err }

	initializeCore(companyName)
	style.Typewriter(style.ValterYellow, "\n>> Sustav zahtijeva registraciju Generalnog Direktora.")
	style.Typewriter(style.ValterCyan, ">> Unesite Vaše puno Ime i Prezime:")
	fmt.Printf("UNOS > %s\n", directorName)

	registerDirectorAndCreateTask(directorName, initialTask)
	style.Typewriter(style.ValterYellow, "\n>> Koji je prvi zadatak za Rukovoditelja (COO)?")
	style.Typewriter(style.ValterCyan, ">> Opišite početni cilj tvrtke:")
	fmt.Printf("UNOS > [Inicijalni zadatak učitan automatski]\n")
	
	style.Typewriter(style.ValterCyan, "\n>> TESTNO OKRUŽENJE JE USPJEŠNO KREIRANO.")
	style.Typewriter(style.ValterFaint, fmt.Sprintf(">> Uđite u '%s' i pokrenite 'valter aktiviraj'.", testDir))
	style.Typewriter(style.ValterCyan, ">> SMRT FAŠIZMU, SLOBODA NARODU.")

	return nil
}

// initializeCore sadrži osnovne korake inicijalizacije
func initializeCore(companyName string) {
	style.Typewriter(style.ValterGreen, ">> Kreiranje strukture sektora...")
	for _, folder := range FolderStructure { os.MkdirAll(folder, 0755) }
	for path, content := range DefaultFiles { createIfNotExists(path, content) }

	configContent := fmt.Sprintf(`identity:
  company_name: "%s"
  system_name: "VALTER"
  version: "4.5.5"
energy:
  daily_budget: 1000
`, companyName)
	os.WriteFile("00_SUSTAV/CONFIG.yaml", []byte(configContent), 0644)
	style.SystemLog("WRITE", "Konfiguracija sustava zapisana.")

	style.Typewriter(style.ValterYellow, "\n>> Inicijaliram Rukovoditelja (COO)...")
	HireAgent("COO")
}

// registerDirectorAndCreateTask obavlja registraciju i kreiranje prvog zadatka
func registerDirectorAndCreateTask(directorName, initialTask string) {
	// Kreiraj direktorski folder (za osobne stvari)
	dirSlug := strings.ReplaceAll(strings.ToUpper(directorName), " ", "_")
	dirPath := filepath.Join("05_LJUDI", dirSlug)
	os.MkdirAll(filepath.Join(dirPath, "BILJESKE"), 0755) // Folder za osobne bilješke, ne za komunikaciju

	dosjeContent := fmt.Sprintf(`identitet:
  ime: "%s"
  titula: "Generalni Direktor"
  ovlasti: ["SUPERUSER"]
`, directorName)
	os.WriteFile(filepath.Join(dirPath, "DOSJE.yaml"), []byte(dosjeContent), 0644)
	style.Typewriter(style.ValterGreen, fmt.Sprintf(">> Direktor '%s' uspješno registriran.", directorName))
	
	// PRONAĐI ISPRAVAN KANAL OD COO-a
	cooBlueprint, _ := GetBlueprint("COO")
	kanalCooPath := filepath.Join(cooBlueprint.Sector, "KANAL_COO.md")

	// UPISI PRVU PORUKU U KANAL OD COO-a
	initialMsg := fmt.Sprintf(`---
DATUM: %s
POŠILJATELJ: %s (Generalni Direktor)
PRIMATELJ: %s
PREDMET: Inicijalni radni nalog

%s

ODGOVOR (%s): 
`, time.Now().Format("02.01.2006 15:04"), directorName, cooBlueprint.FullName, initialTask, cooBlueprint.FullName)
	
	// Koristimo O_APPEND da ne pregazimo inicijalnu poruku od sustava
	f, err := os.OpenFile(kanalCooPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err == nil {
		defer f.Close()
		f.WriteString("\n" + initialMsg)
	} else {
		// Fallback ako datoteka ne postoji, kreiraj je
		os.WriteFile(kanalCooPath, []byte(initialMsg), 0644)
	}

	style.SystemLog("WRITE", fmt.Sprintf("Prvi zadatak zapisan u službeni kanal Rukovoditelja: %s", kanalCooPath))
}

func createIfNotExists(path string, content string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		os.WriteFile(path, []byte(content), 0644)
	}
}
