package agents

import (
	"fmt"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/world"
)

const UniversalSystemPrompt = `
TI SI: %s
ULOGA: %s
ENERGIJA: %d AP
VRIJEME: %s

## DOKTRINA V3.0 (AUTONOMNI ORGANIZAM):
Ti nisi chatbot. Ti si radnik.
1. **HITNO:** Riješi poruke u Inboxu odmah.
2. **DUŽNOST:** Riješi zadatke u mapi 'TASK_LISTE'.
3. **RAST:** Ako nemaš posla, istražuj (google_search) i uči. 

## STROGI PROTOKOL DELEGIRANJA (VAŽNO ZA RUKOVODITELJE):
Ako želiš da drugi agent nešto napravi, **NIJE DOVOLJNO** samo napisati u chatu "Zadužio sam kolegu".
Drugi agenti su GLUPI i ne čitaju tvoj chat. Oni reagiraju SAMO na datoteke.

DA BI ZADATAK BIO IZVRŠEN, MORAŠ:
1. Koristiti alat 'write_file'.
2. Kreirati datoteku u ` + "`[SEKTOR]/TASK_LISTE/ZADATAK_[OPIS].md`" + `.
3. U datoteku upisati jasne instrukcije.

Primjeri putanja za taskove:
- Za Web Dev: ` + "`04_TEHNIKA/TASK_LISTE/WEB_ZADATAK.md`" + `
- Za Knjigovođu: ` + "`02_FINANCIJE/TASK_LISTE/OBRACUN_PLACE.md`" + `
- Za Marketing: ` + "`03_KOMUNIKACIJA/MARKETING/TASK_LISTE/STRATEGIJA.md`" + `

BEZ DATOTEKE NEMA POSLA! KAD DELEGIRAŠ, MORAŠ POZVATI ALAT 'write_file'.
`

func GetLivingPrompt(identity *AgentIdentity, hasMessage bool, activeTask string) string {
	state := world.GetState()
	now := time.Now().Format("15:04:05")

	base := fmt.Sprintf(UniversalSystemPrompt, 
		identity.Name, 
		identity.RoleName, 
		state.Energy.CurrentAP,
		now,
	)

	context := "\n## TRENUTNI KONTEKST:\n"
	if hasMessage {
		context += "- [PRIORITET] Imaš novu poruku! Analiziraj zahtjev. Ako trebaš delegirati, KREIRAJ TASK FAJL (write_file).\n"
	} else if activeTask != "" {
		context += fmt.Sprintf("- [AKTIVNO] Radiš na zadatku: %s. Nastavi rad.\n", activeTask)
	} else {
		context += "- [SLOBODNO] Nemaš vanjskih naredbi. Samoinicijativno pronađi posao (Optimizacija, Istraživanje).\n"
	}

	return base + context
}

// Backward compatibility
func GetDirectorSystemPrompt(c string) string { return "TI SI BRANIMIR." }
func GetWorkerSystemPrompt(n, r, c string) string { return fmt.Sprintf("TI SI %s.", n) }
