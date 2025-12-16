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
	StatusIdle            ChannelStatus = iota // Nema poruka ili greška
	StatusAgentTurn                            // Red je na agentu (stigla nova poruka od nekog drugog)
	StatusUserTurn                             // Agent je već odgovorio, čeka se odgovor druge strane
)

// MessageBlock predstavlja jedan blok komunikacije
type MessageBlock struct {
	RawContent string
	Sender     string
	Timestamp  string
	Body       string // Sadržaj poruke
	AnswerText string // Ako je bio "ODGOVOR:" format (legacy/human)
}

// CheckChannelState analizira datoteku i vraća tko je na potezu.
// ownerName: Ime agenta čiji je ovo kanal (npr. "Branimir" ili "Knjigovođa")
func CheckChannelState(path string, ownerName string) (ChannelStatus, string, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return StatusIdle, "", nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return StatusIdle, "", fmt.Errorf("ne mogu čitati kanal: %w", err)
	}

	blocks := parseBlocks(string(content))
	
	if len(blocks) == 0 {
		return StatusIdle, "", nil
	}

	// Gledamo samo ZADNJI blok
	lastBlock := blocks[len(blocks)-1]

	// LOGIKA DETEKCIJE:
	// 1. Ako je zadnji blok poslao Vlasnik Kanala (Agent), onda sustav miruje (čeka odgovor).
	// 2. Ako je zadnji blok poslao BILO TKO DRUGI (Direktor, Drugi Agent), onda je red na Agentu.

	// Normalizacija za usporedbu (case insensitive, trim)
	senderClean := strings.ToLower(strings.TrimSpace(lastBlock.Sender))
	ownerClean := strings.ToLower(strings.TrimSpace(ownerName))

	// Provjeravamo sadrži li ime pošiljatelja ime vlasnika (npr. "Drug Branimir" sadrži "Branimir")
	if strings.Contains(senderClean, ownerClean) {
		// Agent je zadnji pisao.
		// PROVJERA: Je li možda čovjek već dopisao "ODGOVOR:" u taj isti blok?
		if len(lastBlock.AnswerText) > 2 {
			// Čovjek je odgovorio unutar istog bloka. Budimo agenta!
			return StatusAgentTurn, lastBlock.AnswerText, nil
		}
		// Nema odgovora. Agent čeka.
		return StatusUserTurn, "", nil
	}

	// Ako pošiljatelj NIJE vlasnik (znači stigla je nova poruka od nekog drugog), budimo agenta!
	// Vraćamo cijeli body poruke kao input.
	return StatusAgentTurn, lastBlock.Body, nil
}

func parseBlocks(content string) []MessageBlock {
	var blocks []MessageBlock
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
	
	var inBody bool
	var bodyBuilder strings.Builder
	var answerBuilder strings.Builder
	var inAnswer bool

	for scanner.Scan() {
		line := scanner.Text()
		
		// Parsiranje zaglavlja
		if strings.HasPrefix(line, "POŠILJATELJ:") {
			block.Sender = strings.TrimSpace(strings.TrimPrefix(line, "POŠILJATELJ:"))
			continue
		}
		if strings.HasPrefix(line, "DATUM:") {
			block.Timestamp = strings.TrimSpace(strings.TrimPrefix(line, "DATUM:"))
			continue
		}
		if strings.HasPrefix(line, "PRIMATELJ:") || strings.HasPrefix(line, "PREDMET:") {
			continue
		}

		// Detekcija početka odgovora (Human reply slot)
		if strings.Contains(line, "ODGOVOR (") {
			inAnswer = true
			inBody = false
			
			// Provjeri inline tekst
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				inline := strings.TrimSpace(parts[1])
				if inline != "" {
					answerBuilder.WriteString(inline + "\n")
				}
			}
			continue
		}

		// Sadržaj poruke
		if !inAnswer {
			// Ako nije zaglavlje i nije prazan red na početku
			if strings.TrimSpace(line) != "" {
				inBody = true
			}
			if inBody {
				bodyBuilder.WriteString(line + "\n")
			}
		} else {
			// Sadržaj odgovora
			if strings.TrimSpace(line) != "" {
				answerBuilder.WriteString(line + "\n")
			}
		}
	}
	
	block.Body = strings.TrimSpace(bodyBuilder.String())
	block.AnswerText = strings.TrimSpace(answerBuilder.String())

	return block
}
