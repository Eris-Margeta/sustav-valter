package tools

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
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

	// Osiguraj da destinacijski folder postoji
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
