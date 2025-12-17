package tools

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// AppendMessageToChannel dodaje novi blok poruke na kraj kanala.
func AppendMessageToChannel(path string, senderName string, senderTitle string, recipient string, subject string, content string) error {
	// Provjera postoji li fajl
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("kanal ne postoji: %s", path)
	}

	timestamp := time.Now().Format("02.01.2006 15:04")
	
	// Osiguravamo da sadržaj završava novim redom radi ljepšeg formata
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}

	messageBlock := fmt.Sprintf(`
---
DATUM: %s
POŠILJATELJ: %s (%s)
PRIMATELJ: %s
PREDMET: %s

%s

ODGOVOR (%s): 
`, timestamp, senderName, senderTitle, recipient, subject, content, recipient)

	// Otvaranje u Append modu
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("ne mogu otvoriti kanal za pisanje: %w", err)
	}
	defer f.Close()

	if _, err := f.WriteString(messageBlock); err != nil {
		return fmt.Errorf("greška pri upisu u kanal: %w", err)
	}

	return nil
}

// ReadLastMessageContent čita odgovor čovjeka (sve nakon 'ODGOVOR:')
// Koristi ga Dispatcher da zna što si ti napisao.
func ReadLastMessageContent(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	text := string(content)
	// Tražimo zadnji marker odgovora
	lastIdx := strings.LastIndex(text, "ODGOVOR (")
	if lastIdx == -1 {
		return "", nil // Nema odgovora
	}

	// Nađemo kraj linije zaglavlja odgovora (gdje završava ime i dvotočka)
	lineEndIdx := strings.Index(text[lastIdx:], "\n")
	
	// Ako nema novog reda, možda je odgovor u istoj liniji
	if lineEndIdx == -1 {
		parts := strings.SplitN(text[lastIdx:], ":", 2)
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1]), nil
		}
		return "", nil
	}

	// Uzimamo sve od kraja zaglavlja do kraja datoteke
	answerPart := text[lastIdx+lineEndIdx:]
	return strings.TrimSpace(answerPart), nil
}

// ReadLastAgentMessage čita tijelo zadnje poruke koju je poslao AGENT.
// Koristi ga Monitor da odredi boju i status u TUI-ju.
func ReadLastAgentMessage(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	
	// Razbijamo na blokove
	blocks := strings.Split(string(content), "---")
	if len(blocks) == 0 {
		return "", nil
	}
	
	// Uzimamo zadnji blok koji nije prazan
	var lastBlock string
	for i := len(blocks) - 1; i >= 0; i-- {
		if strings.TrimSpace(blocks[i]) != "" {
			lastBlock = blocks[i]
			break
		}
	}
	
	if lastBlock == "" {
		return "", nil
	}
	
	// Tražimo tijelo poruke (između PREDMET i ODGOVOR)
	// Format: PREDMET: ... \n\n [TIJELO] \n\n ODGOVOR ...
	
	lines := strings.Split(lastBlock, "\n")
	var bodyBuilder strings.Builder
	inBody := false
	
	for _, line := range lines {
		// Prekidamo čitanje kad naiđemo na odgovor
		if strings.HasPrefix(line, "ODGOVOR (") {
			break 
		}
		
		if inBody {
			bodyBuilder.WriteString(line + "\n")
		}
		
		// Tijelo počinje nakon linije PREDMET, ali moramo preskočiti prazan red
		if strings.HasPrefix(line, "PREDMET:") {
			inBody = true
		}
	}
	
	return strings.TrimSpace(bodyBuilder.String()), nil
}
