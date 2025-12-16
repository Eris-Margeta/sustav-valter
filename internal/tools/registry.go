package tools

import "github.com/google/generative-ai-go/genai"

// GetGeminiTools vraća definicije svih alata dostupnih agentima.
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
							"path":    {Type: genai.TypeString, Description: "Relativna putanja (npr. '01_UPRAVA/izvjestaj.md')."},
							"content": {Type: genai.TypeString, Description: "Sadržaj datoteke."},
						},
						Required: []string{"path", "content"},
					},
				},
				{
					Name:        "read_file",
					Description: "Čita sadržaj postojeće datoteke.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path": {Type: genai.TypeString, Description: "Relativna putanja do datoteke."},
						},
						Required: []string{"path"},
					},
				},
				{
					Name:        "move_file",
					Description: "Premješta ili preimenuje datoteku. KORISTI OVO za arhiviranje završenih zadataka (npr. u mapu ARHIVA ili DONE) ili promjenu imena.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"source_path": {Type: genai.TypeString, Description: "Trenutna putanja datoteke."},
							"dest_path":   {Type: genai.TypeString, Description: "Nova putanja datoteke."},
						},
						Required: []string{"source_path", "dest_path"},
					},
				},
				{
					Name:        "lock_file",
					Description: "ZAKLJUČAVA datoteku za tvoju upotrebu. Koristi ovo PRIJE nego počneš uređivati važan kod da spriječiš druge agente da ga diraju.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path": {Type: genai.TypeString, Description: "Putanja datoteke koju želiš rezervirati."},
						},
						Required: []string{"path"},
					},
				},
				{
					Name:        "unlock_file",
					Description: "OTKLJUČAVA datoteku. Koristi ovo ODMAH nakon što završiš s uređivanjem.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path": {Type: genai.TypeString, Description: "Putanja datoteke."},
						},
						Required: []string{"path"},
					},
				},
				{
					Name:        "run_shell_command",
					Description: "Izvršava bash komandu u terminalu. OPREZ: Koristi samo za čitanje (ls, cat, grep) ili pokretanje vlastitih skripti.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"command": {Type: genai.TypeString, Description: "Bash komanda."},
						},
						Required: []string{"command"},
					},
				},
				{
					Name:        "google_search",
					Description: "Pretražuje internet za informacijama (zakoni, cijene, novosti).",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"query": {Type: genai.TypeString, Description: "Upit za pretraživanje."},
						},
						Required: []string{"query"},
					},
				},
				{
					Name:        "hire_agent",
					Description: "Zapošljava novog AI agenta iz kataloga.",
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
