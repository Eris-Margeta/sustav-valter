package tools

import (
	"fmt"

	"github.com/Eris-Margeta/sustav-valter/internal/world"
)

// ExecutePMTool usmjerava pozive alata za upravljanje projektima prema world logici.
// Ovu funkciju poziva Brain.go kada detektira PM alat.
func ExecutePMTool(toolName string, args map[string]interface{}, agentID string) (string, error) {
	switch toolName {
	case "pm_read_board":
		return world.GetBoardSummary()

	case "pm_create_project":
		name, _ := args["name"].(string)
		desc, _ := args["description"].(string)
		
		if name == "" {
			return "", fmt.Errorf("naziv projekta je obavezan")
		}
		
		id, err := world.CreateProject(name, desc, agentID)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("PROJEKT KREIRAN: %s (ID: %s). Sada možete dodavati zadatke u ovaj projekt.", name, id), nil

	case "pm_create_task":
		projID, _ := args["project_id"].(string)
		title, _ := args["title"].(string)
		desc, _ := args["description"].(string)
		assignee, _ := args["assignee"].(string)
		priority, _ := args["priority"].(string)

		// Validacija
		if projID == "" || title == "" || assignee == "" {
			return "", fmt.Errorf("nedostaju obavezni parametri (project_id, title ili assignee)")
		}

		id, err := world.CreateTask(projID, title, desc, assignee, priority, agentID)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("ZADATAK USPJEŠNO KREIRAN: '%s' (ID: %s) -> %s. Agent će vidjeti ovaj zadatak na ploči.", title, id, assignee), nil

	case "pm_update_status":
		taskID, _ := args["task_id"].(string)
		status, _ := args["status"].(string)
		comment, _ := args["comment"].(string)

		if taskID == "" || status == "" {
			return "", fmt.Errorf("task_id i status su obavezni")
		}

		err := world.UpdateTaskStatus(taskID, status, comment, agentID)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Status zadatka %s uspješno ažuriran na [%s].", taskID, status), nil

	default:
		return "", fmt.Errorf("nepoznat PM alat: %s", toolName)
	}
}
