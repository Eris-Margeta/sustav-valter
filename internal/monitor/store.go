package monitor

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Globalno spremište logova (Thread-safe)
var (
	logMutex     sync.RWMutex
	debugLogs    []string // Za TUI
	activityLogs []string // Za TUI
	
	// Putanje do log datoteka
	logDir       = filepath.Join("00_SUSTAV", "LOGOVI")
	debugLogPath = filepath.Join("00_SUSTAV", "LOGOVI", "system_debug.log")
	workLogPath  = filepath.Join("00_SUSTAV", "LOGOVI", "dnevnik_rada.md")
)

const MaxLogHistory = 100

// InitLogger inicijalizira sustav za logiranje.
// Poziva se iz main.go nakon što smo sigurni da smo u rootu tvrtke.
func InitLogger() error {
	return os.MkdirAll(logDir, 0755)
}

// AddDebugLog dodaje tehnički log i piše ga na disk
func AddDebugLog(tag, message string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	timestamp := time.Now().Format("15:04:05")
	date := time.Now().Format("02.01.2006")
	entry := fmt.Sprintf("[%s] %s: %s", timestamp, tag, message)
	
	// 1. Dodaj u memoriju za TUI
	debugLogs = append(debugLogs, entry)
	if len(debugLogs) > MaxLogHistory {
		debugLogs = debugLogs[len(debugLogs)-MaxLogHistory:]
	}

	// 2. Zapiši na disk (Real-time append)
	// Koristimo O_APPEND|O_CREATE|O_WRONLY da ne pregazimo stari log
	f, err := os.OpenFile(debugLogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		defer f.Close()
		fileEntry := fmt.Sprintf("[%s %s] %s: %s\n", date, timestamp, tag, message)
		f.WriteString(fileEntry)
	}
}

// AddActivityLog dodaje poslovni log i piše ga na disk
func AddActivityLog(message string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	timestamp := time.Now().Format("15:04")
	date := time.Now().Format("02.01.2006")
	entry := fmt.Sprintf("%s > %s", timestamp, message)

	// 1. Dodaj u memoriju za TUI
	activityLogs = append(activityLogs, entry)
	if len(activityLogs) > MaxLogHistory {
		activityLogs = activityLogs[len(activityLogs)-MaxLogHistory:]
	}

	// 2. Zapiši na disk
	f, err := os.OpenFile(workLogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		defer f.Close()
		// Markdown format za dnevnik rada (da bude čitljivo menadžmentu)
		fileEntry := fmt.Sprintf("- **[%s %s]** %s\n", date, timestamp, message)
		f.WriteString(fileEntry)
	}
}

// GetRecentLogs vraća kopiju logova za TUI
func GetRecentLogs() ([]string, []string) {
	logMutex.RLock()
	defer logMutex.RUnlock()

	// Kopiramo sliceve da izbjegnemo race condition prilikom renderiranja UI-a
	debugCopy := make([]string, len(debugLogs))
	copy(debugCopy, debugLogs)

	activityCopy := make([]string, len(activityLogs))
	copy(activityCopy, activityLogs)

	return activityCopy, debugCopy
}
