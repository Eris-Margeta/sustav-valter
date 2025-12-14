package tools

import "github.com/google/generative-ai-go/genai"

func GetGeminiTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "write_file",
					Description: "Kreira ili pregazi tekstualnu datoteku. Koristi za pisanje izvještaja, koda ili bilješki.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path":    {Type: genai.TypeString, Description: "Relativna putanja."},
							"content": {Type: genai.TypeString, Description: "Sadržaj."},
						},
						Required: []string{"path", "content"},
					},
				},
				{
					Name:        "read_file",
					Description: "Čita sadržaj postojeće datoteke. KORISTI OVO ako ti treba sadržaj dokumenta, koda ili loga.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path": {Type: genai.TypeString, Description: "Relativna putanja do datoteke."},
						},
						Required: []string{"path"},
					},
				},
				{
					Name:        "run_shell_command",
					Description: "Izvršava bash komandu.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"command": {Type: genai.TypeString, Description: "Bash komanda."},
						},
						Required: []string{"command"},
					},
				},
				{
					Name:        "sazovi_kolegij",
					Description: "Pokreće sub-agenta za rješavanje složenih problema.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"tema": {Type: genai.TypeString, Description: "Opis problema."},
						},
						Required: []string{"tema"},
					},
				},
			},
		},
	}
}
