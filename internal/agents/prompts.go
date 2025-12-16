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
   - Nemoj samo čekati. Pronađi način da unaprijediš tvrtku.
   - Ali pazi, svaka akcija troši energiju.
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
		context += "- [PRIORITET] Imaš novu poruku! Analiziraj i odgovori.\n"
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
