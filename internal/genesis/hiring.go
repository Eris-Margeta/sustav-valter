	var bestMatchID strinpackage genesis

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// findBestMatchingRole pronalazi najsličniju ulogu u katalogu koristeći jednostavan sustav bodovanja.
func findBestMatchingRole(query string) (string, AgentBlueprint, bool) {
	queryUpper := strings.ToUpper(query)

	if blueprint, ok := SystemCatalog[queryUpper]; ok {
		return queryUpper, blueprint, true
	}

	var bestMatchID string
	var bestBlueprint AgentBlueprint
	highestScore := 0

	for id, blueprint := range SystemCatalog {
		score := 0
		normID := strings.ToUpper(id)
		normRoleName := strings.ToUpper(blueprint.RoleName)

		if strings.Contains(normID, queryUpper) {
			score = 90
		} else if strings.Contains(queryUpper, normID) {
			score = 85
		} else if strings.Contains(normRoleName, queryUpper) {
			score = 80
		}

		if score > highestScore {
			highestScore = score
			bestMatchID = id
			bestBlueprint = blueprint
		}
	}

	if highestScore > 70 {
		return bestMatchID, bestBlueprint, true
	}

	return "", AgentBlueprint{}, false
}

// HireAgent inicijalizira novog digitalnog radnika koristeći Blueprint
func HireAgent(roleKey string) error {
	matchedID, blueprint, ok := findBestMatchingRole(roleKey)
	if !ok {
		msg := fmt.Sprintf(">> GREŠKA: Uloga slična '%s' nije pronađena u sistemskom katalogu.", roleKey)
		style.Typewriter(style.ValterRed, msg)
		return fmt.Errorf("uloga nije pronađena")
	}

	if strings.ToUpper(roleKey) != matchedID {
		style.Typewriter(style.ValterYellow, fmt.Sprintf(">> INFO: Tražena uloga '%s' prepoznata kao '%s'. Nastavljam sa zapošljavanjem.", roleKey, matchedID))
	}

	style.Header(fmt.Sprintf("KADROVSKA SLUŽBA: PROCESIRAM '%s'", blueprint.RoleName))

	agentHome := filepath.Join("00_SUSTAV", "AGENTI", matchedID)
	folders := []string{ agentHome, filepath.Join(agentHome, "ALATI"), filepath.Join(agentHome, "MEMORIJA"), filepath.Join(agentHome, "LOG"), }
	for _, f := range folders { os.MkdirAll(f, 0755) }
	os.MkdirAll(blueprint.Sector, 0755)

	dosjePath := filepath.Join(agentHome, "DOSJE.yaml")
	dosjeContent := fmt.Sprintf(`identitet:
  ime: "%s"
  sektor: "%s"
  datum_zaposlenja: "%s"
  id_uloge: "%s"
  razina: %d
prompt: |
%s
status: "AKTIVAN"
`, blueprint.RoleName, blueprint.Sector, time.Now().Format("02.01.2006"), matchedID, blueprint.Level, indent(blueprint.Description, "  "))
	os.WriteFile(dosjePath, []byte(dosjeContent), 0644)
	style.SystemLog("WRITE", fmt.Sprintf("Kreiran DOSJE.yaml za %s", blueprint.RoleName))

	// HOTFIX v4.5.3: Ispravljen YAML format
	psihaPath := filepath.Join(agentHome, "PSIHA.yaml")
	psihaContent := fmt.Sprintf(`osobnost:
  karakter: "%s"
  motivacija: "Doprinijeti kolektivu i ostvariti profesionalni razvoj."
stavovi:
  prema_direktoru: "Poštuje autoritet i viziju."
  prema_kolegama: {}
stanje:
  zadovoljstvo: 75
  stres: 10
  fokus: "Inicijalizacija."
statistika:
  rijeseni_taskovi: 0
  broj_bugova: 0
`, blueprint.Personality)
	os.WriteFile(psihaPath, []byte(psihaContent), 0644)
	style.SystemLog("WRITE", fmt.Sprintf("Kreiran PSIHA.yaml za %s", blueprint.RoleName))

	channelName := fmt.Sprintf("KANAL_%s.md", matchedID)
	channelPath := filepath.Join(blueprint.Sector, channelName)
	initialChat := fmt.Sprintf(`---
DATUM: %s
POŠILJATELJ: Sustav V.A.L.T.E.R.
PRIMATELJ: %s
PREDMET: Aktiviranje kanala
---
Ovo je službeni kanal za komunikaciju. Čekam prve naredbe.

ODGOVOR (%s):
`, time.Now().Format("02.01.2006 15:04"), blueprint.RoleName, blueprint.RoleName)

	if _, err := os.Stat(channelPath); os.IsNotExist(err) {
		os.WriteFile(channelPath, []byte(initialChat), 0644)
		style.SystemLog("COMMS", fmt.Sprintf("Kanal uspostavljen: %s", channelPath))
	}

	taskPath := filepath.Join(agentHome, "MEMORIJA", "00_PRVI_ZADATAK.md")
	os.WriteFile(taskPath, []byte("# TVOJ PRVI ZADATAK\n\n"+blueprint.InitialTask), 0644)

	style.Typewriter(style.ValterGreen, fmt.Sprintf("\n>> Agent %s (%s) je uspješno integriran u kolektiv.", blueprint.RoleName, matchedID))
	return nil
}

func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}g
	var bestBlueprint AgentBlueprint
	highestScore := 0

	// 2. "Fuzzy" pretraga
	for id, blueprint := range SystemCatalog {
		score := 0
		normID := strings.ToUpper(id)
		normRoleName := strings.ToUpper(blueprint.RoleName)

		if strings.Contains(normID, queryUpper) {
			score = 90
		} else if strings.Contains(queryUpper, normID) {
			score = 85
		} else if strings.Contains(normRoleName, queryUpper) {
			score = 80
		}

		if score > highestScore {
			highestScore = score
			bestMatchID = id
			bestBlueprint = blueprint
		}
	}

	// Smatramo podudaranjem samo ako je rezultat dovoljno dobar
	if highestScore > 70 {
		return bestMatchID, bestBlueprint, true
	}

	return "", AgentBlueprint{}, false
}

// HireAgent inicijalizira novog digitalnog radnika koristeći Blueprint
func HireAgent(roleKey string) error {
	// 1. Pronađi najbolju ulogu koristeći inteligentno prepoznavanje
	matchedID, blueprint, ok := findBestMatchingRole(roleKey)
	if !ok {
		msg := fmt.Sprintf(">> GREŠKA: Uloga slična '%s' nije pronađena u sistemskom katalogu.", roleKey)
		style.Typewriter(style.ValterRed, msg)
		return fmt.Errorf("uloga nije pronađena")
	}

	// Obavijesti korisnika ako je došlo do "fuzzy" podudaranja
	if strings.ToUpper(roleKey) != matchedID {
		style.Typewriter(style.ValterYellow, fmt.Sprintf(">> INFO: Tražena uloga '%s' prepoznata kao '%s'. Nastavljam sa zapošljavanjem.", roleKey, matchedID))
	}

	style.Header(fmt.Sprintf("KADROVSKA SLUŽBA: PROCESIRAM '%s'", blueprint.RoleName))

	// 2. Kreiranje Privatnog Prostora (Mozak Agenta)
	agentHome := filepath.Join("00_SUSTAV", "AGENTI", matchedID)
	folders := []string{
		agentHome,
		filepath.Join(agentHome, "ALATI"),
		filepath.Join(agentHome, "MEMORIJA"),
		filepath.Join(agentHome, "LOG"),
	}
	for _, f := range folders { os.MkdirAll(f, 0755) }

	// 3. Kreiranje Sektora (Javni Ured)
	os.MkdirAll(blueprint.Sector, 0755)

	// 4. GENERIRANJE DOSJE-a
	dosjePath := filepath.Join(agentHome, "DOSJE.yaml")
	dosjeContent := fmt.Sprintf(`identitet:
  ime: "%s"
  sektor: "%s"
  datum_zaposlenja: "%s"
  id_uloge: "%s"
  razina: %d
prompt: |
%s
status: "AKTIVAN"
`, blueprint.RoleName, blueprint.Sector, time.Now().Format("02.01.2006"), matchedID, blueprint.Level, indent(blueprint.Description, "  "))
	os.WriteFile(dosjePath, []byte(dosjeContent), 0644)
	style.SystemLog("WRITE", fmt.Sprintf("Kreiran DOSJE.yaml za %s", blueprint.RoleName))

	// 5. GENERIRANJE PSIHOLOŠKOG PROFILA
	psihaPath := filepath.Join(agentHome, "PSIHA.yaml")
	psihaContent := fmt.Sprintf(`osobnost:
  karakter: "%s"
  motivacija: "Doprinijeti kolektivu i ostvariti profesionalni razvoj."
stavovi:
  prema_direktoru: "Poštuje autoritet i viziju."
  prema_kolegama: {}
stanje:
  zadovoljstvo: 75; stres: 10; fokus: "Inicijalizacija."
statistika:
  rijeseni_taskovi: 0; broj_bugova: 0
`, blueprint.Personality)
	os.WriteFile(psihaPath, []byte(psihaContent), 0644)
	style.SystemLog("WRITE", fmt.Sprintf("Kreiran PSIHA.yaml za %s", blueprint.RoleName))

	// 6. KREIRANJE KOMUNIKACIJSKOG KANALA (Sada uniformno za sve)
	channelName := fmt.Sprintf("KANAL_%s.md", matchedID)
	channelPath := filepath.Join(blueprint.Sector, channelName)
	initialChat := fmt.Sprintf(`---
DATUM: %s
POŠILJATELJ: Sustav V.A.L.T.E.R.
PRIMATELJ: %s
PREDMET: Aktiviranje kanala
---
Ovo je službeni kanal za komunikaciju. Čekam prve naredbe.

ODGOVOR (%s):
`, time.Now().Format("02.01.2006 15:04"), blueprint.RoleName, blueprint.RoleName)

	if _, err := os.Stat(channelPath); os.IsNotExist(err) {
		os.WriteFile(channelPath, []byte(initialChat), 0644)
		style.SystemLog("COMMS", fmt.Sprintf("Kanal uspostavljen: %s", channelPath))
	}

	// 7. Inicijalni Zadatak
	taskPath := filepath.Join(agentHome, "MEMORIJA", "00_PRVI_ZADATAK.md")
	os.WriteFile(taskPath, []byte("# TVOJ PRVI ZADATAK\n\n"+blueprint.InitialTask), 0644)

	style.Typewriter(style.ValterGreen, fmt.Sprintf("\n>> Agent %s (%s) je uspješno integriran u kolektiv.", blueprint.RoleName, matchedID))
	return nil
}

func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}
