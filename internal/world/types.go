package world

import "time"

// Cjenik Akcija (v4.5.7 - Atomic Energy)
// Naplata se vrši na razini Providera (HTTP Request)
const (
	CostThink      = 0  // Besplatno (pokriveno kroz APICall)
	CostAPICall    = 1  // Atomski trošak jednog zahtjeva prema AI
	CostSearch     = 5  // Dodatni trošak za vanjski svijet
	CostHire       = 50 // Visoki trošak administracije
	CostRead       = 0
	CostWrite      = 0
	CostToolUse    = 0
	CostSelfImprov = 0 
)

// Operativne Faze Sustava
const (
	PhasePlanning  = "PLANIRANJE" // Strategija i PM
	PhaseExecution = "IZVEDBA"    // Rad
	PhaseReview    = "REVIZIJA"   // QA
)

// Energetske Zone
const (
	EnergySafeLevel = 200 // Iznad ovoga je sve OK
	EnergySoftLimit = 100 // Ispod ovoga agenti završavaju posao i ne počinju novi
	EnergyCritical  = 20  // Hard stop
)

// --- PROJECT MANAGEMENT STRUKTURE ---

type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "TODO"
	TaskStatusInProgress TaskStatus = "IN_PROGRESS"
	TaskStatusBlocked    TaskStatus = "BLOCKED"
	TaskStatusReview     TaskStatus = "REVIEW"
	TaskStatusDone       TaskStatus = "DONE"
)

type PMTask struct {
	ID          string     `json:"id"`
	ProjectID   string     `json:"project_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Assignee    string     `json:"assignee"` // RoleID (npr. "DEV_BACKEND")
	Status      TaskStatus `json:"status"`
	Priority    string     `json:"priority"` // LOW, MEDIUM, HIGH, CRITICAL
	CreatedBy   string     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Comments    []string   `json:"comments"` 
}

type PMProject struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"` 
	Owner       string    `json:"owner"`  
	CreatedAt   time.Time `json:"created_at"`
}

type PMBoard struct {
	Projects []PMProject `json:"projects"`
	Tasks    []PMTask    `json:"tasks"`
	LastMod  time.Time   `json:"last_mod"`
}

// --- WORLD STATE ---

type FileLock struct {
	FilePath  string    `json:"file_path"`
	OwnerID   string    `json:"owner_id"`
	LockedAt  time.Time `json:"locked_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type WorldState struct {
	Energy struct {
		CurrentAP int       `json:"current_ap"`
		MaxAP     int       `json:"max_ap"`
		LastReset time.Time `json:"last_reset"`
	} `json:"energy"`

	Phase  string              `json:"phase"`
	Locks  map[string]FileLock `json:"locks"`
	Agents map[string]*AgentRuntime `json:"agents"`

	GlobalStats struct {
		TotalTasksCompleted int `json:"total_tasks_completed"`
		TotalAPSpent        int `json:"total_ap_spent"`
		DayCounter          int `json:"day_counter"`
	} `json:"stats"`
}

type AgentRuntime struct {
	Name              string    `json:"name"`
	Role              string    `json:"role"`
	Status            string    `json:"status"`
	CurrentGoal       string    `json:"current_goal"`
	LastAction        time.Time `json:"last_action"`      // Kad je zadnji put nešto napravio
	LastProcessedTime time.Time `json:"last_processed_at"` // NOVO: Kad je zadnji put procesirao okolinu
}
