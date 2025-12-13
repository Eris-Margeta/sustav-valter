package tools

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

// DefaultIgnoreList sadrži "Hardcoded" pravila koja se UVIJEK primjenjuju
var DefaultIgnoreList = []string{
	".git",
	".DS_Store",
	".idea",
	".vscode",
	"node_modules",
	"vendor",
	"dist",
	"build",
	"bin",
	"valter", // Ignoriraj samu binarnu datoteku
	"valter.exe",
	"go.sum",
	"komande.txt",
	".valterignore", // Ne trebamo slati ni ignore file
}

// RunDctxAndGetContext skenira direktorij pametno, štedeći tokene
func RunDctxAndGetContext(rootPath string) (string, string, bool, error) {
	var treeBuilder strings.Builder
	var contentBuilder strings.Builder

	treeBuilder.WriteString("<DIRECTORY_TREE>\n")

	// Učitaj dodatna pravila iz .valterignore
	// Ova pravila se DODAJU na DefaultIgnoreList
	customRules := loadIgnoreRules(rootPath)

	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(rootPath, path)
		if relPath == "." {
			return nil
		}

		// 1. Provjera Ignore pravila (Hardcoded + Custom)
		if shouldIgnore(relPath, d.Name(), customRules) {
			if d.IsDir() {
				return filepath.SkipDir // Preskoči cijeli direktorij
			}
			return nil // Preskoči datoteku
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		// 2. Izgradnja Stabla
		if d.IsDir() {
			treeBuilder.WriteString(fmt.Sprintf("[D] %s\n", relPath))
		} else {
			// Provjera je li binarna datoteka
			isBin, _ := isBinaryFile(path)

			// Oznaka u stablu
			binaryTag := ""
			if isBin {
				binaryTag = " (BINARY)"
			}
			treeBuilder.WriteString(fmt.Sprintf("[F] %s (SIZE: %d)%s\n", relPath, info.Size(), binaryTag))

			// 3. Dodavanje Sadržaja (Samo ako nije binarno i nije preveliko)
			if !isBin {
				// Limitiramo veličinu pojedinog fajla na 50KB da ne zagušimo kontekst
				if info.Size() < 50000 {
					content, err := os.ReadFile(path)
					if err == nil {
						contentBuilder.WriteString(fmt.Sprintf("\n<FILE_CONTENT PATH=\"%s\">\n", relPath))
						contentBuilder.WriteString(string(content))
						contentBuilder.WriteString(fmt.Sprintf("\n</FILE_CONTENT>\n"))
					}
				} else {
					contentBuilder.WriteString(fmt.Sprintf("\n<FILE_CONTENT PATH=\"%s\">\n[SKIPPED - FILE TOO LARGE]\n</FILE_CONTENT>\n", relPath))
				}
			}
		}
		return nil
	})

	treeBuilder.WriteString("</DIRECTORY_TREE>\n")

	// Spajamo stablo i sadržaj
	fullOutput := treeBuilder.String() + contentBuilder.String()

	// Generiramo verziju
	version := fmt.Sprintf("V-%d", time.Now().Unix())

	return fullOutput, version, false, err
}

// shouldIgnore provjerava nalazi li se fajl na BILO KOJOJ listi
func shouldIgnore(relPath string, name string, customRules []string) bool {
	// 1. Provjera Default liste (Apsolutni zakon)
	for _, pattern := range DefaultIgnoreList {
		// Provjeravamo točno ime ili ako putanja počinje s tim (za foldere)
		if name == pattern || strings.HasPrefix(relPath, pattern+string(os.PathSeparator)) || relPath == pattern {
			return true
		}
	}

	// 2. Provjera Custom pravila iz .valterignore
	for _, rule := range customRules {
		// Čistimo pravilo od slashova na kraju
		cleanRule := strings.TrimSuffix(rule, "/")
		
		if name == cleanRule || strings.HasPrefix(relPath, cleanRule) {
			return true
		}
		// Podrška za wildcard * (jednostavna)
		if strings.Contains(cleanRule, "*") {
			if matched, _ := filepath.Match(cleanRule, name); matched {
				return true
			}
		}
	}

	return false
}

// loadIgnoreRules pokušava učitati .valterignore
func loadIgnoreRules(rootPath string) []string {
	var rules []string

	path := filepath.Join(rootPath, ".valterignore")
	content, err := os.ReadFile(path)
	if err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(content))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" && !strings.HasPrefix(line, "#") {
				rules = append(rules, line)
			}
		}
	}
	return rules
}

// isBinaryFile detektira je li fajl binaran čitajući prvih 512 bajta
func isBinaryFile(path string) (bool, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".pdf", ".zip", ".tar", ".gz", ".7z", ".exe", ".bin", ".o", ".ico", ".dll", ".so":
		return true, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	buffer := make([]byte, 512)
	n, err := f.Read(buffer)
	if err != nil && n == 0 {
		return false, nil
	}

	for i := 0; i < n; i++ {
		if buffer[i] == 0 {
			return true, nil
		}
	}

	contentType := http.DetectContentType(buffer[:n])

	if strings.Contains(contentType, "octet-stream") {
		return !utf8.Valid(buffer[:n]), nil
	}

	if strings.HasPrefix(contentType, "image/") ||
		strings.HasPrefix(contentType, "audio/") ||
		strings.HasPrefix(contentType, "video/") {
		return true, nil
	}

	return false, nil
}
