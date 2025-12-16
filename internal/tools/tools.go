package tools

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"gopkg.in/yaml.v3"
)

// RunDctxAndGetContext koristi napredni dctx paket za skeniranje sustava.
func RunDctxAndGetContext(rootPath string) (string, string, bool, error) {
	style.SystemLog("DCTX", "Pokrećem dubinsko skeniranje (Full Scan)...")

	result, err := dctx.Run(rootPath)
	if err != nil {
		return "", "", false, fmt.Errorf("greška u modulu vida (dctx): %w", err)
	}

	if !result.HasChanged {
		style.SystemLog("DCTX", fmt.Sprintf("Stanje nepromijenjeno (%s).", result.Version))
		msg := fmt.Sprintf("(Sustav Valter: Stanje datotečnog sustava je nepromijenjeno od verzije %s.)", result.Version)
		return msg, result.Version, true, nil
	}

	style.SystemLog("DCTX", fmt.Sprintf("Nova verzija: %s", result.Version))
	return result.Content, result.Version, false, nil
}

// GetDirectoryTree vraća SAMO popis datoteka (bez sadržaja).
func GetDirectoryTree(rootPath string) (string, error) {
	var sb strings.Builder
	sb.WriteString("<FILE_SYSTEM_STRUCTURE>\n")

	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		
		relPath, _ := filepath.Rel(rootPath, path)
		if relPath == "." { return nil }

		// Ignoriramo teške foldere ručno radi brzine
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" || d.Name() == "00_SUSTAV" {
				return filepath.SkipDir
			}
			sb.WriteString(fmt.Sprintf("[D] %s\n", relPath))
		} else {
			// Ignoriramo binarne i nebitne fajlove
			if strings.HasSuffix(d.Name(), ".sum") || strings.HasSuffix(d.Name(), ".log") {
				return nil
			}
			sb.WriteString(fmt.Sprintf("[F] %s\n", relPath))
		}
		return nil
	})

	sb.WriteString("</FILE_SYSTEM_STRUCTURE>\n")
	sb.WriteString("(NAPOMENA: Sadržaj datoteka nije učitan radi štednje resursa. Ako ti treba sadržaj, koristi alat 'read_file'.)")
	
	return sb.String(), err
}

// ReadFile čita sadržaj jedne datoteke (Alat za AI).
func ReadFile(path string) (string, error) {
	if strings.Contains(path, "..") {
		return "", fmt.Errorf("sigurnosni protokol: zabranjen pristup izvan korijena")
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("greška pri čitanju: %v", err)
	}

	if len(content) > 50000 {
		return string(content[:50000]) + "\n... [SADRŽAJ SKRAĆEN]", nil
	}

	return string(content), nil
}

// WriteFile zapisuje sadržaj u datoteku.
func WriteFile(path string, content string) (string, error) {
	if strings.Contains(path, "..") {
		return "", fmt.Errorf("sigurnosni protokol: zabranjeno korištenje '..' u putanji")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("greška pri kreiranju direktorija: %v", err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("greška pri zapisu: %v", err)
	}

	style.SystemLog("IO", fmt.Sprintf("Zapisan spis: %s (%d bajtova)", path, len(content)))
	return fmt.Sprintf("Uspješno kreiran dokument: %s", path), nil
}

// MoveFile premješta ili preimenuje datoteku.
func MoveFile(sourcePath, destPath string) (string, error) {
	if strings.Contains(sourcePath, "..") || strings.Contains(destPath, "..") {
		return "", fmt.Errorf("sigurnosni protokol: zabranjeno korištenje '..' u putanji")
	}

	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("greška pri kreiranju destinacijskog direktorija: %v", err)
	}

	if err := os.Rename(sourcePath, destPath); err != nil {
		return "", fmt.Errorf("greška pri premještanju: %v", err)
	}

	style.SystemLog("IO", fmt.Sprintf("Premješteno: %s -> %s", sourcePath, destPath))
	return fmt.Sprintf("Uspješno premješteno: %s -> %s", sourcePath, destPath), nil
}

// RunShellCommand izvršava bash naredbu.
func RunShellCommand(command string) (string, error) {
	style.SystemLog("SHELL", fmt.Sprintf("Izvršavam nalog: %s", command))

	cmd := exec.Command("bash", "-c", command)
	output, err := cmd.CombinedOutput()
	result := string(output)

	if err != nil {
		return fmt.Sprintf("Greška pri izvršavanju: %v\nOutput:\n%s", err, result), nil
	}

	if len(result) > 2000 {
		result = result[:2000] + "\n... [OUTPUT SKRAĆEN RAD UŠTEDE RESURSA] ..."
	}

	if strings.TrimSpace(result) == "" {
		result = "[Komanda izvršena uspješno, nema ispisa]"
	}

	return result, nil
}

// --- NOVI ALATI (v4.5) ---

// setNestedValue je pomoćna funkcija za sigurno postavljanje vrijednosti u ugniježđenoj mapi.
func setNestedValue(data map[string]interface{}, path []string, value interface{}) {
	current := data
	for i, key := range path {
		if i == len(path)-1 {
			current[key] = value
			return
		}
		
		var next map[string]interface{}
		if subMap, ok := current[key].(map[string]interface{}); ok {
			next = subMap
		} else if subMap, ok := current[key].(map[interface{}]interface{}); ok {
			next = make(map[string]interface{})
			for k, v := range subMap {
				if strKey, ok := k.(string); ok {
					next[strKey] = v
				}
			}
			current[key] = next
		} else {
			next = make(map[string]interface{})
			current[key] = next
		}
		current = next
	}
}

// UpdatePsychology ažurira YAML datoteku psihološkog profila agenta.
func UpdatePsychology(agentID, fieldPath, newValue string) (string, error) {
	psihaPath := filepath.Join("00_SUSTAV", "AGENTI", agentID, "PSIHA.yaml")

	data, err := os.ReadFile(psihaPath)
	if err != nil {
		return "", fmt.Errorf("psihološki profil nije pronađen za %s: %w", agentID, err)
	}

	var psihaMap map[string]interface{}
	if err := yaml.Unmarshal(data, &psihaMap); err != nil {
		return "", fmt.Errorf("ne mogu parsirati PSIHA.yaml: %w", err)
	}

	var typedValue interface{}
	if intVal, err := strconv.Atoi(newValue); err == nil {
		typedValue = intVal
	} else {
		typedValue = newValue
	}

	parts := strings.Split(fieldPath, ".")
	setNestedValue(psihaMap, parts, typedValue)

	updatedData, err := yaml.Marshal(&psihaMap)
	if err != nil {
		return "", fmt.Errorf("ne mogu generirati novi YAML: %w", err)
	}
	
	if err := os.WriteFile(psihaPath, updatedData, 0644); err != nil {
		return "", fmt.Errorf("ne mogu zapisati promjene u PSIHA.yaml: %w", err)
	}
	
	style.SystemLog("PSYCHE", fmt.Sprintf("Agent %s ažurirao profil: %s -> %s", agentID, fieldPath, newValue))
	return fmt.Sprintf("Psihološki profil uspješno ažuriran: %s postavljeno na %s.", fieldPath, newValue), nil
}

// DelegateTask kreira datoteku zadatka za drugog agenta.
func DelegateTask(assigneeID, taskTitle, taskDescription, sectorPath string) (string, error) {
	assigneeID = strings.ToUpper(assigneeID)
	
	reg, err := regexp.Compile("[^a-zA-Z0-9_]+")
    if err != nil {
        return "", err
    }
	sanitizedTitle := strings.Trim(reg.ReplaceAllString(strings.ToLower(taskTitle), "_"), "_")

	taskDir := filepath.Join(sectorPath, "TASK_LISTE")
	if err := os.MkdirAll(taskDir, 0755); err != nil {
		return "", fmt.Errorf("ne mogu kreirati direktorij za zadatke: %w", err)
	}

	filename := fmt.Sprintf("TASK_%s_%s.md", assigneeID, sanitizedTitle)
	filePath := filepath.Join(taskDir, filename)

	content := fmt.Sprintf(
`# ZADATAK: %s

**DODIJELJENO:** %s
**STATUS:** [NOVO]
**KREIRAO:** Sustav (putem delegiranja)
**DATUM:** %s

---

%s`, taskTitle, assigneeID, time.Now().Format("02.01.2006"), taskDescription)

	if err := os.WriteFile(filePath, []byte(strings.TrimSpace(content)), 0644); err != nil {
		return "", fmt.Errorf("greška pri zapisu datoteke zadatka: %w", err)
	}

	style.SystemLog("DELEGATE", fmt.Sprintf("Novi zadatak '%s' dodijeljen agentu %s", taskTitle, assigneeID))
	return fmt.Sprintf("Zadatak '%s' uspješno kreiran i dodijeljen agentu %s.", taskTitle, assigneeID), nil
}
