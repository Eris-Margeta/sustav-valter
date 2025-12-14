package monitor

import (
	"fmt"
	"sync"
	"time"
)

// Globalno spremište logova (Thread-safe)
var (
	logMutex     sync.RWMutex
	debugLogs    []string // Sirovi logovi (Desni panel)
	activityLogs []string // Poslovni logovi (Lijevi panel)
)

const MaxLogHistory = 50 // Pamtimo zadnjih 50 linija

// AddDebugLog dodaje tehnički log (poziva ga style.SystemLog)
func AddDebugLog(tag, message string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	timestamp := time.Now().Format("15:04:05")
	entry := fmt.Sprintf("[%s] %s: %s", timestamp, tag, message)
	
	debugLogs = append(debugLogs, entry)
	if len(debugLogs) > MaxLogHistory {
		debugLogs = debugLogs[1:]
	}
}

// AddActivityLog dodaje poslovni log (poziva ga Dispatcher kad se nešto stvarno dogodi)
func AddActivityLog(message string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	timestamp := time.Now().Format("15:04")
	entry := fmt.Sprintf("%s > %s", timestamp, message)

	activityLogs = append(activityLogs, entry)
	if len(activityLogs) > MaxLogHistory {
		activityLogs = activityLogs[1:]
	}
}

// GetRecentLogs vraća kopiju logova za TUI (da izbjegnemo race conditions pri crtanju)
func GetRecentLogs() ([]string, []string) {
	logMutex.RLock()
	defer logMutex.RUnlock()

	// Kopiramo sliceve
	debugCopy := make([]string, len(debugLogs))
	copy(debugCopy, debugLogs)

	activityCopy := make([]string, len(activityLogs))
	copy(activityCopy, activityLogs)

	return activityCopy, debugCopy
}
