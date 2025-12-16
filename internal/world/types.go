package world

import "time"

// Cjenik Akcija (v3.2 - Orchestration Update)
// Potičemo rad (I/O), naplaćujemo kognitivni napor.
const (
	CostThink      = 1  // Bazna cijena jednog ciklusa mozga
	CostRead       = 0  // Besplatno (potičemo čitanje konteksta)
	CostWrite      = 0  // Besplatno (potičemo stvaranje)
	CostSearch     = 5  // Skupo! Neka koriste samo kad moraju.
	CostHire       = 50 // Vrlo skupo.
	CostSelfImprov = 10 // Učenje
	CostToolUse    = 0  // Korištenje alata je besplatno (osim Searcha)
)

// Operativne Faze Sustava
const (
	PhasePlanning  = "PLANIRANJE" // Samo Branimir i Arhitekt
	PhaseExecution = "IZVEDBA"    // Svi radnici (Locking aktivan)
	PhaseReview    = "REVIZIJA"   // QA i Branimir
)

type FileLock struct {
	FilePath  string    `json:"file_path"`
	OwnerID   string    `json:"owner_id"`   // Tko drži fajl (npr. "DEV_FRONTEND")
	LockedAt  time.Time `json:"locked_at"`
	ExpiresAt time.Time `json:"expires_at"` // Sigurnosni mehanizam (da ne ostane zaključano zauvijek)
}

type WorldState struct {
	Energy struct {
		CurrentAP int       `json:"current_ap"`
		MaxAP     int       `json:"max_ap"`
		LastReset time.Time `json:"last_reset"`
	} `json:"energy"`

	// NOVO: Orkestracija
	Phase string `json:"phase"` 
	
	// NOVO: Mutex za datoteke
	Locks map[string]FileLock `json:"locks"` 

	Agents map[string]*AgentRuntime `json:"agents"`
	
	GlobalStats struct {
		TotalTasksCompleted int `json:"total_tasks_completed"`
		TotalAPSpent        int `json:"total_ap_spent"`
		DayCounter          int `json:"day_counter"`
	} `json:"stats"`
}

type AgentRuntime struct {
	Name        string    `json:"name"`
	Role        string    `json:"role"`
	Status      string    `json:"status"`
	CurrentGoal string    `json:"current_goal"`
	LastAction  time.Time `json:"last_action"`
}
