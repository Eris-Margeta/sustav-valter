package tools

import "github.com/google/generative-ai-go/genai"

// GetGeminiTools vraća definicije svih alata dostupnih agentima.
func GetGeminiTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				// --- ALATI ZA RAD S DATOTEKAMA ---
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
					Description: "Premješta ili preimenuje datoteku. Koristi za arhiviranje završenih zadataka.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"source_path": {Type: genai.TypeString, Description: "Trenutna putanja datoteke."},
							"dest_path":   {Type: genai.TypeString, Description: "Nova putanja datoteke."},
						},
						Required: []string{"source_path", "dest_path"},
					},
				},

				// --- ALATI ZA SURADNJU (LOCKING) ---
				{
					Name:        "lock_file",
					Description: "ZAKLJUČAVA datoteku. Koristi ovo PRIJE nego počneš uređivati važan kod.",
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

				// --- ALATI ZA UPRAVLJANJE I SVIJEST (NOVO v4.5) ---
				{
					Name:        "delegate_task",
					Description: "Kreira novi zadatak u .md formatu i dodjeljuje ga drugom agentu.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"assignee_id":      {Type: genai.TypeString, Description: "ID uloge agenta kojem se zadatak dodjeljuje (npr. 'DEV_FRONTEND')."},
							"task_title":       {Type: genai.TypeString, Description: "Kratak, jasan naslov zadatka bez specijalnih znakova."},
							"task_description": {Type: genai.TypeString, Description: "Detaljan opis zadatka u Markdown formatu."},
							"sector_path":      {Type: genai.TypeString, Description: "Putanja do sektora gdje treba kreirati TASK_LISTE (npr. '04_TEHNIKA')."},
						},
						Required: []string{"assignee_id", "task_title", "task_description", "sector_path"},
					},
				},
				{
					Name:        "update_psychology",
					Description: "Ažurira tvoj interni psihološki profil (stanje, zadovoljstvo, stres, mišljenje o kolegama).",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"field_path": {Type: genai.TypeString, Description: "Putanja do polja koje se mijenja, odvojena točkom (npr. 'stanje.stres' ili 'stavovi.prema_kolegama.PROJECT_MANAGER')."},
							"new_value":  {Type: genai.TypeString, Description: "Nova vrijednost za polje. Za brojeve upiši kao string, npr. '85'."},
						},
						Required: []string{"field_path", "new_value"},
					},
				},

				// --- OSTALI ALATI ---
				{
					Name:        "run_shell_command",
					Description: "Izvršava bash komandu u terminalu. OPREZ: Koristi samo za čitanje ili pokretanje vlastitih skripti.",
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
					Description: "Pretražuje internet za informacijama.",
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
					Description: "Zapošljava novog AI agenta iz kataloga (Samo za Upravu).",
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
