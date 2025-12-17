package tools

import "github.com/google/generative-ai-go/genai"

// GetGeminiTools vraća definicije svih alata dostupnih agentima.
func GetGeminiTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				// --- PROJECT MANAGEMENT (CENTRALNI REGISTAR) ---
				{
					Name:        "pm_read_board",
					Description: "Čita stanje svih projekata i zadataka na centralnoj ploči. KORISTI OVO PRIJE NEGO ŠTO KREIRAŠ NOVI ZADATAK da izbjegneš duplikate.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{}, // Nema parametara
					},
				},
				{
					Name:        "pm_create_project",
					Description: "Kreira novi projekt u centralnom registru (Samo za Rukovoditelje).",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"name":        {Type: genai.TypeString, Description: "Ime projekta (npr. 'Web_Redizajn')."},
							"description": {Type: genai.TypeString, Description: "Kratak opis cilja projekta."},
						},
						Required: []string{"name", "description"},
					},
				},
				{
					Name:        "pm_create_task",
					Description: "Kreira novi zadatak i dodjeljuje ga agentu. Ovo je sada PRIMARNI NAČIN delegiranja.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"project_id":  {Type: genai.TypeString, Description: "ID projekta kojem zadatak pripada (vidi pm_read_board)."},
							"title":       {Type: genai.TypeString, Description: "Jasan naslov zadatka."},
							"description": {Type: genai.TypeString, Description: "Detaljan opis što treba učiniti."},
							"assignee":    {Type: genai.TypeString, Description: "RoleID agenta (npr. 'DEV_BACKEND')."},
							"priority":    {Type: genai.TypeString, Description: "LOW, MEDIUM, HIGH ili CRITICAL."},
						},
						Required: []string{"project_id", "title", "description", "assignee", "priority"},
					},
				},
				{
					Name:        "pm_update_status",
					Description: "Ažurira status postojećeg zadatka. Obavezno koristi kad počneš ili završiš posao.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"task_id": {Type: genai.TypeString, Description: "ID zadatka (npr. 'TSK-12345')."},
							"status":  {Type: genai.TypeString, Description: "Novi status: TODO, IN_PROGRESS, BLOCKED, REVIEW, DONE."},
							"comment": {Type: genai.TypeString, Description: "Kratak komentar o napretku ili razlogu blokade."},
						},
						Required: []string{"task_id", "status"},
					},
				},

				// --- DATOTEKE ---
				{
					Name:        "write_file",
					Description: "Kreira ili pregazi tekstualnu datoteku. OBAVEZNO ZAKLJUČAJ (lock_file) PRIJE PISANJA.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path":    {Type: genai.TypeString, Description: "Relativna putanja."},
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
					Description: "Premješta ili preimenuje datoteku.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"source_path": {Type: genai.TypeString, Description: "Trenutna putanja datoteke."},
							"dest_path":   {Type: genai.TypeString, Description: "Nova putanja datoteke."},
						},
						Required: []string{"source_path", "dest_path"},
					},
				},

				// --- SURADNJA (LOCKING) ---
				{
					Name:        "lock_file",
					Description: "ZAKLJUČAVA datoteku. Koristi ovo PRIJE 'write_file'.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path": {Type: genai.TypeString, Description: "Putanja datoteke."},
						},
						Required: []string{"path"},
					},
				},
				{
					Name:        "unlock_file",
					Description: "OTKLJUČAVA datoteku. Koristi ODMAH nakon završetka rada.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"path": {Type: genai.TypeString, Description: "Putanja datoteke."},
						},
						Required: []string{"path"},
					},
				},

				// --- MENTALNO ZDRAVLJE I ANALITIKA ---
				{
					Name:        "update_psychology",
					Description: "Ažurira tvoj interni psihološki profil (stanje, fokus, stres).",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"field_path": {Type: genai.TypeString, Description: "Polje (npr. 'stanje.fokus')."},
							"new_value":  {Type: genai.TypeString, Description: "Nova vrijednost."},
						},
						Required: []string{"field_path", "new_value"},
					},
				},

				// --- OSTALI ALATI ---
				{
					Name:        "run_shell_command",
					Description: "Izvršava bash komandu. KORISTI OPREZNO. Prvo provjeri OS (`uname -a`).",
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
					Description: "Pretražuje internet. Za lokalne stvari koristi HRVATSKI jezik.",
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
					Description: "Zapošljava novog AI agenta (Samo uz odobrenje Strategije).",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"role_id": {Type: genai.TypeString, Description: "ID uloge iz kataloga."},
						},
						Required: []string{"role_id"},
					},
				},
				
				// Deprecated ali ostavljamo radi kompatibilnosti starih promptova dok se ne ažuriraju
				{
					Name:        "delegate_task",
					Description: "ZASTARJELO: Koristi 'pm_create_task' umjesto ovoga.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"assignee_id":      {Type: genai.TypeString},
							"task_title":       {Type: genai.TypeString},
							"task_description": {Type: genai.TypeString},
							"sector_path":      {Type: genai.TypeString},
						},
						Required: []string{"assignee_id", "task_title", "task_description", "sector_path"},
					},
				},
			},
		},
	}
}
