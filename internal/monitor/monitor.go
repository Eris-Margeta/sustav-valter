package monitor

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// AgentState opisuje što agent trenutno radi
type AgentState struct {
	Name   string
	Role   string
	Status string // MIROVANJE, KOMUNIKACIJA, RAD
	Action string
}

type SystemState struct {
	Agents []AgentState
	Logs   []string
}

// DosjeStruct za čitanje YAML-a
type DosjeStruct struct {
	Identitet struct {
		Ime string `yaml:"ime"`
	} `yaml:"identitet"`
}

func GetCurrentState() SystemState {
	state := SystemState{
		Logs:   []string{},
		Agents: []AgentState{},
	}

	// 1. Uvijek dodaj BRANIMIRA (On je poseban, on je Kernel)
	state.Agents = append(state.Agents, AgentState{
		Name:   "BRANIMIR",
		Role:   "UPRAVA (COO)",
		Status: "RAD", // On uvijek radi (Daemon)
		Action: "Nadzire operacije...",
	})

	// 2. Skeniraj mapu 00_SUSTAV/AGENTI za ostale radnike
	agentsDir := filepath.Join("00_SUSTAV", "AGENTI")
	entries, err := os.ReadDir(agentsDir)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") {
				continue
			}

			// Pročitaj DOSJE da dobiješ pravo ime
			dosjePath := filepath.Join(agentsDir, entry.Name(), "DOSJE.yaml")
			agentName := strings.ReplaceAll(entry.Name(), "_", " ") // Fallback
			
			data, err := os.ReadFile(dosjePath)
			if err == nil {
				var dosje DosjeStruct
				if err := yaml.Unmarshal(data, &dosje); err == nil && dosje.Identitet.Ime != "" {
					agentName = dosje.Identitet.Ime
				}
			}

			// Odredi status (Ovo ćemo kasnije poboljšati čitanjem logova agenta)
			// Za sada: Ako ima svježih fajlova u ALATI ili MEMORIJA, znači da radi
			status := "MIROVANJE"
			action := "Spreman za zadatak."

			// Jednostavna logika statusa:
			state.Agents = append(state.Agents, AgentState{
				Name:   strings.ToUpper(agentName),
				Role:   entry.Name(), // ID Uloge
				Status: status,
				Action: action,
			})
		}
	}

	// Sortiraj agente po imenu da ne skaču po ekranu
	sort.Slice(state.Agents, func(i, j int) bool {
		return state.Agents[i].Name < state.Agents[j].Name
	})

	return state
}
