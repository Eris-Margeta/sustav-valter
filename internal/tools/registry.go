package tools

import "github.com/google/generative-ai-go/genai"

// GetGeminiTools vraća definicije svih alata dostupnih agentima.
func GetGeminiTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{

				{
					Name:        "write_file",
					Description: "Kreira ili pregazi tekstualnu datoteku. Koristi za pisanje izvještaja, koda ili bilješki. OBAVEZNO koristi za spremanje novog znanja.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path":    {Type: genai.TypeString, Description: "Relativna putanja (npr. '01_UPRAVA/izvjestaj.md')."},
							"content": {Type: genai.TypeString, Description: "Sadržaj datoteke."},
						},
						Required: []string{"path", "content"},
					},
				},
				{
					Name:        "read_file",
					Description: "Čita sadržaj postojeće datoteke. Koristi ovo prije nego što doneseš zaključak o nekom dokumentu.",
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
					Description: "Izvršava bash komandu u terminalu. OPREZ: Koristi samo za čitanje (ls, cat, grep) ili pokretanje vlastitih skripti. Ne briši podatke!",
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
					Description: "Pokreće sub-agenta za rješavanje složenih problema ili dubinsku analizu.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"tema": {Type: genai.TypeString, Description: "Detaljan opis problema koji treba riješiti."},
						},
						Required: []string{"tema"},
					},
				},
				// POPRAVAK: Definiramo google_search kao funkciju, a ne kao struct
				{
					Name:        "google_search",
					Description: "Pretražuje internet za informacijama koje nemaš u lokalnom sustavu (zakoni, cijene, novosti).",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"query": {Type: genai.TypeString, Description: "Upit za pretraživanje (npr. 'Porezna stopa na dohodak 2025 Hrvatska')."},
						},
						Required: []string{"query"},
					},
				},
				{
					Name:        "hire_agent",
					Description: "Zapošljava novog AI agenta iz kataloga. KORISTITI SAMO UZ ODOBRENJE DIREKTORA. Dostupne uloge: KNJIGOVODA, MARKETING_DIREKTOR, COPYWRITER, HR_VODITELJ, TAJNICA, DEV_BACKEND, DEV_FRONTEND, PRODAJA, ANALITICAR.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"role_id": {Type: genai.TypeString, Description: "ID uloge iz kataloga (npr. 'KNJIGOVODA')."},
						},
						Required: []string{"role_id"},
					},
				},
			},
		},
	}
}
