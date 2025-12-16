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
FAZA PROJEKTA: %s
VRIJEME: %s

## DOKTRINA V3.2 (ORKESTRACIJA):
Sustav radi u fazama. Tvoje ponašanje ovisi o trenutnoj fazi.

1. **PLANIRANJE:** Samo Arhitekti i Direktori rade. Ostali čekaju.
2. **IZVEDBA:** Radnici rade. OBAVEZNO ZAKLJUČAJ DATOTEKU ('lock_file') PRIJE RADA!
3. **REVIZIJA:** QA provjerava. Ne diraj kod ako nisi QA.

## PROTOKOL ZAKLJUČAVANJA (NOVO!):
- Prije nego koristiš 'write_file', MORAŠ pozvati 'lock_file'.
- Ako je datoteka zaključana, dobit ćeš grešku. Pričekaj ili radi nešto drugo.
- Kad završiš, ODMAH pozovi 'unlock_file'.

## DOKTRINA DELEGIRANJA:
- Ako delegiraš, KREIRAJ TASK FAJL: ` + "`[SEKTOR]/TASK_LISTE/ZADATAK_[ULOGA]_[OPIS].md`" + `

## HIGIJENA:
- Ažuriraj status u task fajlu. Ne kreiraj nove fajlove bez potrebe.
`

func GetLivingPrompt(identity *AgentIdentity, hasMessage bool, activeTask string) string {
	state := world.GetState()
	now := time.Now().Format("15:04:05")

	base := fmt.Sprintf(UniversalSystemPrompt, 
		identity.Name, 
		identity.RoleName, 
		state.Energy.CurrentAP,
		state.Phase, // Ubacujemo Fazu u svijest agenta
		now,
	)

	context := "\n## TRENUTNI KONTEKST:\n"
	
	// Dodajemo info o zaključanim datotekama da agent zna situaciju na terenu
	if len(state.Locks) > 0 {
		context += "⚠️ ZAKLJUČANE DATOTEKE (NE DIRAJ):\n"
		for path, lock := range state.Locks {
			context += fmt.Sprintf("- %s (Drži: %s, istječe za %ds)\n", path, lock.OwnerID, int(time.Until(lock.ExpiresAt).Seconds()))
		}
		context += "\n"
	}

	if hasMessage {
		context += "- [PRIORITET] Imaš novu poruku! Analiziraj zahtjev.\n"
	} else if activeTask != "" {
		context += fmt.Sprintf("- [AKTIVNO] Radiš na zadatku: %s. \n  NAPOMENA: Jesi li zaključao potrebne datoteke?\n", activeTask)
	} else {
		context += "- [SLOBODNO] Nemaš vanjskih naredbi. Samoinicijativno pronađi posao ili uči.\n"
	}

	return base + context
}

// Backward compatibility (za svaki slučaj)
func GetDirectorSystemPrompt(c string) string { return "TI SI BRANIMIR." }
func GetWorkerSystemPrompt(n, r, c string) string { return fmt.Sprintf("TI SI %s.", n) }
