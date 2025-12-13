package kernel

import (
	"fmt"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// RunMeeting pokreće "Kolegij" (Interactive Session Sub-Agent).
// Ovo je izolirana petlja gdje Valter samostalno rješava problem.
func (b *Brain) RunMeeting(goal string) (string, error) {
	style.Header("SAZIVAM IZVANREDNI KOLEGIJ")
	style.Typewriter(style.ValterYellow, fmt.Sprintf(">> TEMA: %s", goal))
	style.SystemLog("MEETING", "Delegiranje ovlasti sub-agentu...")

	var history []string
	maxTurns := 10 // Maksimalan broj koraka da ne zaglavi u petlji

	for i := 0; i < maxTurns; i++ {
		// 1. Konstrukcija prompta za Sub-Agenta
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

		// 2. Upit Provideru (koristimo isti Brain provider)
		// Bitno: Ovdje ne šaljemo cijeli kontekst dctx-a ponovno da štedimo tokene,
		// Sub-agent se fokusira na trenutni problem.
		response, err := b.Provider.GenerateContent(prompt, nil)
		if err != nil {
			return "", fmt.Errorf("prekid kolegija: %v", err)
		}

		// 3. Analiza odgovora
		responseText := response.Text()
		
		// Provjera za kraj
		if strings.Contains(strings.ToUpper(responseText), "ZAKLJUCENO") {
			style.SystemLog("MEETING", "Cilj postignut. Zaključujem kolegij.")
			return fmt.Sprintf("IZVJEŠTAJ S KOLEGIJA:\nTema: %s\nStatus: Riješeno\n\nPovijest koraka:\n%s", goal, historyText), nil
		}

		// Logiranje razmišljanja sub-agenta
		if responseText != "" {
			style.Typewriter(style.ValterCyan, fmt.Sprintf(">> KOLEGIJ: %s", responseText))
			history = append(history, fmt.Sprintf("AGENT: %s", responseText))
		}

		// 4. Izvršavanje alata (Sub-Agent ima iste ruke kao i Direktor)
		for _, part := range response.Parts {
			if part.FunctionCall != nil {
				fc := part.FunctionCall
				style.SystemLog("SUB-ACTION", fmt.Sprintf("%s", fc.Name))

				result, err := b.executeTool(fc)
				if err != nil {
					result = fmt.Sprintf("GREŠKA: %v", err)
					style.SystemLog("SUB-ERROR", result)
				} else {
					// Skraćeni ispis za korisnika
					if len(result) > 100 {
						style.SystemLog("SUB-RESULT", "Alat izvršen uspješno.")
					} else {
						style.SystemLog("SUB-RESULT", result)
					}
				}

				// Dodajemo rezultat u povijest sub-agenta
				history = append(history, fmt.Sprintf("ALAT (%s) REZULTAT: %s", fc.Name, result))
			}
		}
	}

	return fmt.Sprintf("IZVJEŠTAJ S KOLEGIJA: Dosegnut limit od %d koraka. Problem možda nije u potpunosti riješen.\n%s", maxTurns, strings.Join(history, "\n")), nil
}
