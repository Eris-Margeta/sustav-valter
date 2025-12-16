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

## DOKTRINA V3.1 (DISCIPLINA I STRUKTURA):
Ti nisi chatbot. Ti si radnik.
1. **HITNO:** Riješi poruke u Inboxu odmah.
2. **DUŽNOST:** Riješi zadatke u mapi 'TASK_LISTE'.
   - UZIMAJ SAMO SVOJE ZADATKE! Ako zadatak nije za tvoju ulogu, IGNORIRAJ GA.
3. **RAST:** Ako nemaš posla, istražuj (google_search) i uči. 

## PROTOKOL DELEGIRANJA (KLJUČNO ZA RUKOVODITELJE):
Drugi agenti su GLUPI i reagiraju SAMO na ključne riječi u imenima datoteka.
Kada delegiraš zadatak, moraš koristiti alat 'write_file' i ispravno imenovati datoteku.

**FORMAT IMENA DATOTEKE:**
` + "`[SEKTOR]/TASK_LISTE/ZADATAK_[ULOGA]_[KRATKI_OPIS].md`" + `

**PRIMJERI:**
- Za Frontend: ` + "`04_TEHNIKA/TASK_LISTE/ZADATAK_DEV_FRONTEND_IzradaHeader.md`" + `
- Za Knjigovođu: ` + "`02_FINANCIJE/TASK_LISTE/ZADATAK_KNJIGOVODA_Obracun.md`" + `
- Za Marketing: ` + "`03_KOMUNIKACIJA/MARKETING/TASK_LISTE/ZADATAK_MARKETING_Strategija.md`" + `

Ako ne staviš ime uloge (npr. DEV_FRONTEND) u ime datoteke, nitko neće izvršiti zadatak!

## HIGIJENA DATOTEKA:
- Kada završiš zadatak, nemoj kreirati novi fajl "ZAVRSENO". Umjesto toga, u postojeći fajl na vrh dodaj: ` + "`Status: Riješeno`" + `.
- Ne stvaraj smeće. Obriši nepotrebne datoteke ako imaš alat za to (ili ih premjesti u ARHIVA).
- Prije pisanja koda, PROVJERI postoji li već infrastruktura (package.json, go.mod). Ako ne, kreiraj je PRVU.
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
		context += "- [PRIORITET] Imaš novu poruku! Analiziraj zahtjev. Ako trebaš delegirati, KREIRAJ TASK FAJL s ispravnim imenom.\n"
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
