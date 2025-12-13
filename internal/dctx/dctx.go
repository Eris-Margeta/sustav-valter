package dctx

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx/diff"
	"github.com/Eris-Margeta/sustav-valter/internal/dctx/formatter"
	"github.com/Eris-Margeta/sustav-valter/internal/dctx/ignore"
	"github.com/Eris-Margeta/sustav-valter/internal/dctx/state"
	"github.com/Eris-Margeta/sustav-valter/internal/dctx/types"
	"github.com/Eris-Margeta/sustav-valter/internal/dctx/walker"
)

const (
	// Ovdje se vidi Valterova struktura
	OutputDir = "00_SUSTAV/CACHE" 
	StateFile = "context_state.gob"
)

type Result struct {
	Content    string
	Version    string
	HasChanged bool
	DiffPath   string
}

func Run(targetDir string) (*Result, error) {
	absTargetDir, err := filepath.Abs(targetDir)
	if err != nil { return nil, fmt.Errorf("resolving path: %w", err) }

	projectName := filepath.Base(absTargetDir)
	outputDirPath := filepath.Join(absTargetDir, OutputDir)
	statePath := filepath.Join(outputDirPath, StateFile)
	contextPath := filepath.Join(outputDirPath, fmt.Sprintf("%s.llmcontext.txt", projectName))

	if err := os.MkdirAll(outputDirPath, 0755); err != nil {
		return nil, fmt.Errorf("creating cache directory: %w", err)
	}

	// 1. Učitavanje prethodnog stanja
	var oldTree *types.Node
	oldVersion := "V0"

	if content, err := os.ReadFile(contextPath); err == nil {
		line, _, _ := bufio.NewReader(strings.NewReader(string(content))).ReadLine()
		header := string(line)
		if strings.HasPrefix(header, formatter.VersionHeaderPrefix) {
			oldVersion = strings.TrimSuffix(strings.TrimPrefix(header, formatter.VersionHeaderPrefix), formatter.VersionHeaderSuffix)
		}
	}

	if tree, err := state.LoadState(statePath); err == nil {
		oldTree = tree
	}

	// 2. Skeniranje
	rules, err := ignore.LoadIgnoreRules(absTargetDir)
	if err != nil { return nil, fmt.Errorf("loading ignore rules: %w", err) }

	newTree, err := walker.WalkDirectory(absTargetDir, rules)
	if err != nil { return nil, fmt.Errorf("walking directory: %w", err) }

	// 3. Usporedba
	var diffReport *diff.DiffReport
	newVersion := "V1"
	hasChanged := true

	if oldTree != nil {
		diffReport, err = diff.CompareTrees(oldTree, newTree, statePath)
		if err != nil {
			// Ako usporedba ne uspije, smatramo da je sve novo
		}
	}

	if oldTree != nil && diffReport != nil {
		if len(diffReport.Entries) == 0 {
			hasChanged = false
			newVersion = oldVersion
		} else {
			newVersion = incrementVersion(oldVersion)
		}
	} else {
		if oldVersion != "V0" { newVersion = incrementVersion(oldVersion) }
	}

	// 4. Zapisivanje rezultata
	diffPath := ""
	if hasChanged || oldTree == nil {
		if err := state.SaveState(statePath, newTree); err != nil { return nil, fmt.Errorf("saving state: %w", err) }
		if err := formatter.GenerateLLMContext(contextPath, newTree, newVersion); err != nil { return nil, fmt.Errorf("writing context: %w", err) }
		
		if oldTree != nil && diffReport != nil && len(diffReport.Entries) > 0 {
			diffPath = filepath.Join(outputDirPath, fmt.Sprintf("%s.llmcontext-%s-diff.txt", projectName, newVersion))
			_ = formatter.GenerateDiff(diffPath, diffReport, newTree, oldVersion, newVersion)
		}
	}

	contentBytes, err := os.ReadFile(contextPath)
	content := ""
	if err == nil { content = string(contentBytes) }

	return &Result{
		Content:    content,
		Version:    newVersion,
		HasChanged: hasChanged,
		DiffPath:   diffPath,
	}, nil
}

func incrementVersion(v string) string {
	v = strings.TrimPrefix(v, "V")
	var major, minor int
	if _, err := fmt.Sscanf(v, "%d.%d", &major, &minor); err == nil { return fmt.Sprintf("V%d.%d", major, minor+1) }
	if _, err := fmt.Sscanf(v, "%d", &major); err == nil { return fmt.Sprintf("V%d.%d", major, 1) }
	return "V1"
}
