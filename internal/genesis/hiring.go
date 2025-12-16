package genesis

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// HireAgent inicijalizira novog digitalnog radnika koristeći Blueprint
func HireAgent(roleKey string) error {
	// 1. Dohvati Blueprint iz Kataloga
	blueprint, ok := GetBlueprint(strings.ToUpper(roleKey))
	if !ok {
		// Ako uloga ne postoji, vraćamo grešku da ne kreiramo "GENERIC" smeće
		return fmt.Errorf("uloga '%s' nije pronađena u katalogu", roleKey)
	}
	
	slug := strings.ToUpper(strings.ReplaceAll(blueprint.RoleName, " ", "_"))
	
	style.Header(fmt.Sprintf("KADROVSKA SLUŽBA: PROCESIRAM '%s'", blueprint.RoleName))

	// 2. Kreiranje Privatnog Prostora (Mozak Agenta)
	agentHome := filepath.Join("00_SUSTAV", "AGENTI", slug)
	folders := []string{
		agentHome,
		filepath.Join(agentHome, "ALATI"),   // Skripte
		filepath.Join(agentHome, "MEMORIJA"), // Znanje
		filepath.Join(agentHome, "LOG"),      // Osobni dnevnik
	}

	for _, f := range folders {
		if err := os.MkdirAll(f, 0755); err != nil {
			return fmt.Errorf("fs error: %w", err)
		}
	}

	// 3. Kreiranje Sektora (Javni Ured)
	if err := os.MkdirAll(blueprint.Sector, 0755); err != nil {
		return fmt.Errorf("sector error: %w", err)
	}

	// 4. GENERIRANJE DOSJE-a
	dosjePath := filepath.Join(agentHome, "DOSJE.yaml")
	
	fullPrompt := fmt.Sprintf(`%s

---
PROTOKOL SAMOSTALNOSTI I SIGURNOSTI (OBAVEZNO):
1. Ti si stručnjak. Ne pitaj za osnovne stvari. Istraži ih (google_search).
2. Tvoji alati nisu unaprijed dani. Ti ih stvaraš (bash, python, go).
3. Svako novo saznanje zapiši u 'MEMORIJA/'.

TEHNIČKI STANDARD (HIGIJENA OKOLINE):
- **PYTHON (v3.12):**
  - STROGO JE ZABRANJENO instalirati pakete globalno (nema 'pip install' u rootu).
  - Za svaki alat/projekt OBAVEZNO kreiraj virtualno okruženje: 'python3 -m venv .venv'
  - Aktiviraj ga prije rada: 'source .venv/bin/activate'
  - Instaliraj pakete isključivo unutar venv-a.
- **NODE.JS / GO:**
  - Sve ovisnosti instaliraj lokalno (node_modules, go.mod). Nema 'npm install -g'.
- **ZABRANA:** Nikada ne mijenjaj sistemske postavke host mašine izvan svog foldera '%s'.
`, blueprint.Description, agentHome)

	dosjeContent := fmt.Sprintf(`identitet:
  ime: "%s"
  sektor: "%s"
  datum_zaposlenja: "%s"
  id_uloge: "%s"
prompt: |
%s
status: "AKTIVAN"
`, blueprint.RoleName, blueprint.Sector, time.Now().Format("02.01.2006"), roleKey, indent(fullPrompt, "  "))

	if err := os.WriteFile(dosjePath, []byte(dosjeContent), 0644); err != nil {
		return err
	}

	// 5. KREIRANJE KOMUNIKACIJSKOG KANALA (FIX)
	// Ovo osigurava da TUI odmah vidi chat, a ne da čekamo da agent nešto napiše.
	channelName := fmt.Sprintf("KANAL_%s.md", slug)
	channelPath := filepath.Join(blueprint.Sector, channelName)
	
	initialChat := fmt.Sprintf(`---
DATUM: %s
POŠILJATELJ: Sustav V.A.L.T.E.R.
PRIMATELJ: %s
PREDMET: Aktiviranje kanala

Ovo je službeni kanal za komunikaciju s Upravom.
Čekam prve naredbe.

ODGOVOR (%s): 
`, time.Now().Format("02.01.2006 15:04"), blueprint.RoleName, blueprint.RoleName)

	// Ne želimo pregaziti ako već postoji (možda smo ponovno zaposlili istog)
	if _, err := os.Stat(channelPath); os.IsNotExist(err) {
		if err := os.WriteFile(channelPath, []byte(initialChat), 0644); err != nil {
			style.SystemLog("ERROR", fmt.Sprintf("Ne mogu kreirati kanal: %v", err))
		} else {
			style.SystemLog("COMMS", fmt.Sprintf("Kanal uspostavljen: %s", channelPath))
		}
	}

	// 6. Inicijalni Zadatak
	taskPath := filepath.Join(agentHome, "MEMORIJA", "00_PRVI_ZADATAK.md")
	os.WriteFile(taskPath, []byte("# TVOJ PRVI ZADATAK\n\n"+blueprint.InitialTask), 0644)

	// 7. Obavijest Upravi
	style.SystemLog("HR", fmt.Sprintf("Agent %s je spreman.", blueprint.RoleName))
	return nil
}

func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}

