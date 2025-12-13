package tools

import "github.com/google/generative-ai-go/genai"

func GetGeminiTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "write_file",
					Description: "Kreira ili pregazi tekstualnu datoteku na navedenoj putanji.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path":    {Type: genai.TypeString, Description: "Relativna putanja (npr. '01_UPRAVA/odluka.md')."},
							"content": {Type: genai.TypeString, Description: "Puni sadržaj datoteke."},
						},
						Required: []string{"path", "content"},
					},
				},
				{
					Name:        "run_shell_command",
					Description: "Izvršava bash komandu. Koristi za provjeru stanja, git, listanje.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"command": {Type: genai.TypeString, Description: "Bash komanda."},
						},
						Required: []string{"command"},
					},
				},
				// --- NOVI ALAT ---
				{
					Name:        "sazovi_kolegij",
					Description: "Pokreće interaktivni proces rješavanja problema (Sub-Agent). Koristi ovo KADA NE ZNAŠ ODGOVOR ili kada moraš istražiti sustav korak-po-korak (npr. debugging, istraživanje API-ja, provjera stanja servera).",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"tema": {Type: genai.TypeString, Description: "Točan opis problema koji sub-agent mora riješiti (npr. 'Saznaj zašto git push ne prolazi')."},
						},
						Required: []string{"tema"},
					},
				},
			},
		},
	}
}
