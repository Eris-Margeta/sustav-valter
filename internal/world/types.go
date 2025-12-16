package world

import "time"

const (
	CostThink       = 1
	CostRead        = 2
	CostWrite       = 5
	CostSearch      = 10
	CostHire        = 50
	CostSelfImprov  = 20
)

type WorldState struct {
	Energy struct {
		CurrentAP int       `json:"current_ap"`
		MaxAP     int       `json:"max_ap"`
		LastReset time.Time `json:"last_reset"`
	} `json:"energy"`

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
