package ignore

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx/types"
)

const DefaultIgnoreFilename = ".valterignore"

// LoadIgnoreRules loads the default rules plus any rules found in the target directory.
func LoadIgnoreRules(baseDirPath string) ([]types.IgnoreRule, error) {
	var rules []types.IgnoreRule

	// 1. Hardcoded Default Rules (Sistemski imunitet)
	defaults := []string{
		".git/",
		".DS_Store",
		"valter",         // Binary
		"valter.exe",     // Binary Windows
		"00_SUSTAV/CACHE/", // Ne skeniraj vlastitu memoriju (infinite loop prevention)
		"*.llmcontext.txt",
		"*.gob",
	}

	for _, pattern := range defaults {
		if rule, ok := ParseIgnorePatternLine(pattern); ok {
			rules = append(rules, rule)
		}
	}

	// 2. Project-Specific Ignore File
	ignorePath := filepath.Join(baseDirPath, DefaultIgnoreFilename)
	file, err := os.Open(ignorePath)
	if err == nil {
		defer func() { _ = file.Close() }()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			if rule, ok := ParseIgnorePatternLine(scanner.Text()); ok {
				rules = append(rules, rule)
			}
		}
	}

	return rules, nil
}

// ParseIgnorePatternLine parses a single line into an IgnoreRule.
func ParseIgnorePatternLine(line string) (types.IgnoreRule, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return types.IgnoreRule{}, false
	}

	rule := types.IgnoreRule{
		Pattern: line,
		Type:    types.PatternTypeInvalid,
	}

	if strings.HasPrefix(line, "!") {
		rule.IsNegation = true
		rule.Pattern = strings.TrimPrefix(line, "!")
	}

	if strings.HasSuffix(rule.Pattern, "/") {
		rule.IsDirOnly = true
		rule.Pattern = strings.TrimSuffix(rule.Pattern, "/")
	}

	if strings.Contains(rule.Pattern, "/") {
		rule.Type = types.PatternTypePath
		if strings.HasSuffix(rule.Pattern, "*") {
			rule.Type = types.PatternTypePrefix
			rule.Pattern = strings.TrimSuffix(rule.Pattern, "*")
		}
	} else if strings.HasPrefix(rule.Pattern, "*") {
		rule.Type = types.PatternTypeSuffix
		rule.Pattern = strings.TrimPrefix(rule.Pattern, "*")
	} else {
		rule.Type = types.PatternTypeBasename
	}

	return rule, true
}

func ShouldIgnoreItem(itemRelativePath, itemName string, isDir bool, rules []types.IgnoreRule) bool {
	ignored := false
	for _, rule := range rules {
		if rule.IsDirOnly && !isDir {
			continue
		}
		matched := false
		switch rule.Type {
		case types.PatternTypePath:
			if itemRelativePath == rule.Pattern { matched = true }
		case types.PatternTypePrefix:
			if strings.HasPrefix(itemRelativePath, rule.Pattern) { matched = true }
		case types.PatternTypeBasename:
			if itemName == rule.Pattern { matched = true }
		case types.PatternTypeSuffix:
			if strings.HasSuffix(itemName, rule.Pattern) { matched = true }
		}

		if matched {
			if rule.IsNegation { ignored = false } else { ignored = true }
		}
	}
	return ignored
}
