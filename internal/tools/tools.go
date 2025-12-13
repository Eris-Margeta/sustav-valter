package tools

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GetContextSnapshot skenira trenutni direktorij i vraća tekstualni prikaz
// Ovo je "Poor man's dctx" - pojednostavljena verzija za početak
func RunDctxAndGetContext(rootPath string) (string, string, bool, error) {
	var sb strings.Builder
	
	sb.WriteString("<DIRECTORY_TREE>\n")
	
	fileContentBuilder := strings.Builder{}

	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Ignoriraj skrivene datoteke (osim .gitignore) i binarni valter
		if d.Name() == ".git" || d.Name() == "valter" || d.Name() == ".DS_Store" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Relativna putanja
		relPath, _ := filepath.Rel(rootPath, path)
		if relPath == "." {
			return nil
		}

		info, _ := d.Info()
		
		if d.IsDir() {
			sb.WriteString(fmt.Sprintf("[D] %s\n", relPath))
		} else {
			sb.WriteString(fmt.Sprintf("[F] %s (SIZE: %d)\n", relPath, info.Size()))
			
			// Dodaj sadržaj samo za tekstualne datoteke i ako nisu prevelike
			if !isBinary(d.Name()) && info.Size() < 20000 {
				content, err := os.ReadFile(path)
				if err == nil {
					fileContentBuilder.WriteString(fmt.Sprintf("\n<FILE_CONTENT PATH=\"%s\">\n", relPath))
					fileContentBuilder.WriteString(string(content))
					fileContentBuilder.WriteString(fmt.Sprintf("\n</FILE_CONTENT>\n"))
				}
			}
		}
		return nil
	})

	sb.WriteString("</DIRECTORY_TREE>\n")
	sb.WriteString(fileContentBuilder.String())

	// Generiraj jednostavnu verziju na temelju vremena (za sada)
	version := fmt.Sprintf("V-%d", time.Now().Unix())

	return sb.String(), version, false, err
}

// Jednostavna provjera ekstenzije
func isBinary(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".pdf", ".zip", ".exe", ".bin":
		return true
	}
	return false
}
