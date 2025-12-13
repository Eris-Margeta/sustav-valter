package tools

import "github.com/google/generative-ai-go/genai"

// GetGeminiTools vraća definicije alata (schema) za Google Gemini.
// Ovo govori AI-u: "Posjedujem ove sposobnosti, ovako se zovu i ovo su im parametri."
func GetGeminiTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "write_file",
					Description: "Kreira ili pregazi tekstualnu datoteku na navedenoj putanji. OBAVEZNO koristi za stvaranje izvještaja, konfiguracija, koda ili bilješki.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path": {
								Type:        genai.TypeString,
								Description: "Relativna putanja do datoteke (npr. '01_UPRAVA/odluka.md' ili 'main.go').",
							},
							"content": {
								Type:        genai.TypeString,
								Description: "Puni tekstualni sadržaj datoteke.",
							},
						},
						Required: []string{"path", "content"},
					},
				},
				{
					Name:        "run_shell_command",
					Description: "Izvršava shell (bash) komandu u terminalu. Koristi za provjeru stanja sustava, git operacije, listanje direktorija ili testiranje.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"command": {
								Type:        genai.TypeString,
								Description: "Bash komanda za izvršavanje (npr. 'ls -la', 'go test ./...').",
							},
						},
						Required: []string{"command"},
					},
				},
			},
		},
	}
}
