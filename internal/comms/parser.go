package comms

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ChannelStatus govori čiji je red za akciju
type ChannelStatus int

const (
	StatusIdle            ChannelStatus = iota // Nema aktivnih razgovora
	StatusWaitingForHuman                      // Agent je pisao zadnji
	StatusHumanReplied                         // Čovjek je odgovorio zadnji
)

// MessageBlock predstavlja jedan blok komunikacije
type MessageBlock struct {
	RawContent string
	Sender     string
	Timestamp  string
	IsAnswered bool
	AnswerText string
}

// CheckChannelState analizira datoteku i vraća tko je na potezu
func CheckChannelState(path string) (ChannelStatus, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return StatusIdle, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return StatusIdle, fmt.Errorf("ne mogu čitati kanal: %w", err)
	}

	blocks := parseBlocks(string(content))
	
	if len(blocks) == 0 {
		return StatusIdle, nil
	}

	// Gledamo samo ZADNJI blok
	lastBlock := blocks[len(blocks)-1]

	if lastBlock.IsAnswered {
		return StatusHumanReplied, nil
	}

	return StatusWaitingForHuman, nil
}

func parseBlocks(content string) []MessageBlock {
	var blocks []MessageBlock
	// Razdvajamo poruke po separatoru
	rawBlocks := strings.Split(content, "---")

	for _, raw := range rawBlocks {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		block := parseSingleBlock(trimmed)
		blocks = append(blocks, block)
	}
	return blocks
}

func parseSingleBlock(raw string) MessageBlock {
	block := MessageBlock{RawContent: raw}
	scanner := bufio.NewScanner(strings.NewReader(raw))
	
	var inAnswerSection bool
	var answerBuilder strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		
		if strings.HasPrefix(line, "POŠILJATELJ:") {
			block.Sender = strings.TrimSpace(strings.TrimPrefix(line, "POŠILJATELJ:"))
		}
		if strings.HasPrefix(line, "DATUM:") {
			block.Timestamp = strings.TrimSpace(strings.TrimPrefix(line, "DATUM:"))
		}

		// Detekcija početka odgovora
		if strings.HasPrefix(line, "ODGOVOR") {
			inAnswerSection = true
			
			// Provjeri ima li teksta u istoj liniji (stari format ili kratki odgovor)
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				inlineText := strings.TrimSpace(parts[1])
				if inlineText != "" {
					answerBuilder.WriteString(inlineText)
					answerBuilder.WriteString("\n")
				}
			}
			continue
		}

		// Skupljamo sve linije odgovora
		if inAnswerSection {
			trimmedLine := strings.TrimSpace(line)
			if trimmedLine != "" {
				answerBuilder.WriteString(trimmedLine)
				answerBuilder.WriteString("\n")
			}
		}
	}
	
	block.AnswerText = strings.TrimSpace(answerBuilder.String())
	
	// PRAVILO: Smatramo da je odgovoreno ako ima više od 2 znaka
	// "Može" ima 4 bajta (UTF-8) ili 4 slova, tako da prolazi.
	if len(block.AnswerText) > 2 {
		block.IsAnswered = true
	}

	return block
}
