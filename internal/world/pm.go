package world

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const PMDBPath = "00_SUSTAV/STATE/projects.json"

var (
	pmMutex sync.RWMutex
)

// InitPM osigurava da postoji direktorij i baza
func InitPM() error {
	pmMutex.Lock()
	defer pmMutex.Unlock()

	dir := filepath.Dir(PMDBPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	if _, err := os.Stat(PMDBPath); os.IsNotExist(err) {
		emptyBoard := PMBoard{
			Projects: []PMProject{},
			Tasks:    []PMTask{},
			LastMod:  time.Now(),
		}
		return saveBoardInternal(&emptyBoard)
	}
	return nil
}

// LoadBoard učitava stanje ploče
func LoadBoard() (*PMBoard, error) {
	pmMutex.RLock()
	defer pmMutex.RUnlock()

	data, err := os.ReadFile(PMDBPath)
	if err != nil {
		return nil, err
	}

	var board PMBoard
	if err := json.Unmarshal(data, &board); err != nil {
		return nil, err
	}
	return &board, nil
}

// CreateProject dodaje novi projekt
func CreateProject(name, description, owner string) (string, error) {
	pmMutex.Lock()
	defer pmMutex.Unlock()

	board, err := loadBoardInternal()
	if err != nil {
		return "", err
	}

	id := fmt.Sprintf("PRJ-%d", time.Now().Unix())
	newProject := PMProject{
		ID:          id,
		Name:        name,
		Description: description,
		Status:      "ACTIVE",
		Owner:       owner,
		CreatedAt:   time.Now(),
	}

	board.Projects = append(board.Projects, newProject)
	if err := saveBoardInternal(board); err != nil {
		return "", err
	}
	return id, nil
}

// CreateTask dodaje novi zadatak u projekt
func CreateTask(projectID, title, description, assignee, priority, createdBy string) (string, error) {
	pmMutex.Lock()
	defer pmMutex.Unlock()

	board, err := loadBoardInternal()
	if err != nil {
		return "", err
	}

	// Validacija projekta
	projectExists := false
	for _, p := range board.Projects {
		if p.ID == projectID {
			projectExists = true
			break
		}
	}
	if !projectExists {
		return "", fmt.Errorf("projekt %s ne postoji", projectID)
	}

	id := fmt.Sprintf("TSK-%d", time.Now().UnixNano()/1000000)
	newTask := PMTask{
		ID:          id,
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		Assignee:    assignee,
		Status:      TaskStatusTodo,
		Priority:    priority,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Comments:    []string{},
	}

	board.Tasks = append(board.Tasks, newTask)
	if err := saveBoardInternal(board); err != nil {
		return "", err
	}
	return id, nil
}

// UpdateTaskStatus mijenja status zadatka i dodaje komentar
func UpdateTaskStatus(taskID, status, comment, user string) error {
	pmMutex.Lock()
	defer pmMutex.Unlock()

	board, err := loadBoardInternal()
	if err != nil {
		return err
	}

	found := false
	for i := range board.Tasks {
		if board.Tasks[i].ID == taskID {
			board.Tasks[i].Status = TaskStatus(status)
			board.Tasks[i].UpdatedAt = time.Now()
			
			if comment != "" {
				formattedComment := fmt.Sprintf("[%s] %s: %s", time.Now().Format("15:04"), user, comment)
				board.Tasks[i].Comments = append(board.Tasks[i].Comments, formattedComment)
			}
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("zadatak %s nije pronađen", taskID)
	}

	return saveBoardInternal(board)
}

// GetBoardSummary vraća tekstualni prikaz za LLM
func GetBoardSummary() (string, error) {
	board, err := LoadBoard()
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("=== CENTRALNA PLOČA PROJEKATA (PM BOARD) ===\n\n")

	if len(board.Projects) == 0 {
		sb.WriteString("Nema aktivnih projekata.\n")
		return sb.String(), nil
	}

	for _, p := range board.Projects {
		sb.WriteString(fmt.Sprintf("PROJEKT [%s]: %s (Owner: %s)\n", p.ID, p.Name, p.Owner))
		sb.WriteString(fmt.Sprintf("Opis: %s\n", p.Description))
		
		// Filtriraj zadatke za ovaj projekt
		tasksFound := false
		for _, t := range board.Tasks {
			if t.ProjectID == p.ID && t.Status != TaskStatusDone {
				tasksFound = true
				sb.WriteString(fmt.Sprintf("  - [%s] %s (%s) -> %s\n", t.ID, t.Title, t.Status, t.Assignee))
			}
		}
		if !tasksFound {
			sb.WriteString("  (Nema aktivnih zadataka)\n")
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

// Interni helperi (bez mutexa jer ga caller drži)
func loadBoardInternal() (*PMBoard, error) {
	data, err := os.ReadFile(PMDBPath)
	if err != nil {
		// Ako fajl ne postoji, vrati praznu ploču umjesto greške
		if os.IsNotExist(err) {
			return &PMBoard{Projects: []PMProject{}, Tasks: []PMTask{}}, nil
		}
		return nil, err
	}
	var board PMBoard
	if err := json.Unmarshal(data, &board); err != nil {
		return nil, err
	}
	return &board, nil
}

func saveBoardInternal(board *PMBoard) error {
	board.LastMod = time.Now()
	data, err := json.MarshalIndent(board, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(PMDBPath, data, 0644)
}
