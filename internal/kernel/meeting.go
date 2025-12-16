package kernel

import (
	"fmt"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// RunMeeting pokreće "Kolegij" (Sub-Agent) s ugrađenim usporavanjem.
func (b *Brain) RunMeeting(goal string) (string, error) {
	style.Header("SAZIVAM IZVANREDNI KOLEGIJ")
	style.Typewriter(style.ValterYellow, fmt.Sprintf(">> TEMA: %s", goal))
	style.SystemLog("MEETING", "Delegiranje ovlasti sub-agentu...")

	var history []string
	maxTurns := 10

	for i := 0; i < maxTurns; i++ {
		// --- OBVEZNO HLAĐENJE (Throttling) ---
		// Prisilno čekamo 10 sekundi prije svakog koraka da izbjegnemo burst limit.
		style.SystemLog("MEETING", fmt.Sprintf("Pauza za razmišljanje (10s)... Korak %d/%d", i+1, maxTurns))
		time.Sleep(10 * time.Second)

		// 1. Konstrukcija prompta
		historyText := strings.Join(history, "\n")
		
		prompt := fmt.Sprintf(`
TI SI: Operativni Agent na izvanrednom kolegiju.
CILJ: %s

TVOJA ZADAĆA:
Koristi dostupne alate (write_file, run_shell_command) da ispuniš cilj.
Analiziraj rezultate alata i donesi sljedeću odluku.

POVIJEST RADA:
%s

AKO JE CILJ ISPUNJEN:
Odgovori samo riječju: ZAKLJUCENO.

AKO NIJE:
Odaberi sljedeći korak (pozovi alat ili daj komentar).
`, goal, historyText)

		// 2. Upit Provideru s RETRY logikom
		var responseText string
		var toolsCalled bool
		
		// Pokušavamo do 3 puta ako dobijemo 429
		for attempt := 0; attempt < 3; attempt++ {
			// Poštuj i globalni limiter
			b.Limiter.Wait()
			
			response, err := b.Provider.GenerateContent(prompt, nil)
			if err != nil {
				if strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "Quota") {
					style.SystemLog("MEETING", fmt.Sprintf("Preopterećenje (429). Čekam 60s (Pokušaj %d/3)...", attempt+1))
					time.Sleep(60 * time.Second)
					continue
				}
				// Prava greška - prekidamo
				return "", fmt.Errorf("fatalna greška na kolegiju: %v", err)
			}
			
			// Uspjeh
			responseText = response.Text()
			
			// Izvršavanje alata
			for _, part := range response.Parts {
				if part.FunctionCall != nil {
					toolsCalled = true
					fc := part.FunctionCall
					style.SystemLog("SUB-ACTION", fmt.Sprintf("%s", fc.Name))

					// POPRAVAK: Dodan ID "KOLEGIJ" kao drugi argument
					result, err := b.executeTool(fc, "KOLEGIJ")
					
					if err != nil {
						result = fmt.Sprintf("GREŠKA: %v", err)
						style.SystemLog("SUB-ERROR", result)
					} else {
						if len(result) > 100 {
							style.SystemLog("SUB-RESULT", "Alat izvršen uspješno.")
						} else {
							style.SystemLog("SUB-RESULT", result)
						}
					}
					history = append(history, fmt.Sprintf("ALAT (%s) REZULTAT: %s", fc.Name, result))
				}
			}
			break // Izlaz iz retry petlje (uspjeh)
		}

		// 3. Analiza kraja
		if strings.Contains(strings.ToUpper(responseText), "ZAKLJUCENO") {
			style.SystemLog("MEETING", "Cilj postignut. Zaključujem kolegij.")
			return fmt.Sprintf("IZVJEŠTAJ S KOLEGIJA:\nTema: %s\nStatus: Riješeno\n\nPovijest koraka:\n%s", goal, historyText), nil
		}

		if responseText != "" && !toolsCalled {
			style.Typewriter(style.ValterCyan, fmt.Sprintf(">> KOLEGIJ: %s", responseText))
			history = append(history, fmt.Sprintf("AGENT: %s", responseText))
		}
	}

	return fmt.Sprintf("IZVJEŠTAJ S KOLEGIJA: Dosegnut limit koraka. Rješenje je možda nepotpuno.\n%s", strings.Join(history, "\n")), nil
}
