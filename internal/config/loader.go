package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config struktura
type Config struct {
	Identity struct {
		CompanyName string `yaml:"company_name"`
		SystemName  string `yaml:"system_name"`
		Version     string `yaml:"version"`
	} `yaml:"identity"`

	Limits struct {
		DailyBudget float64 `yaml:"daily_budget"`
	} `yaml:"limits"`

	// Dinamičke postavke iz ENV
	AI struct {
		Provider string 
		Model    string 
		RPM      int    
		Keys     struct {
			Gemini     string
			OpenRouter string
			// NOVO: Ključevi za pretraživanje
			GoogleSearchKey string 
			GoogleSearchCX  string 
		}
	}
}

func LoadConfig() (*Config, error) {
	configPath := filepath.Join("00_SUSTAV", "CONFIG.yaml")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("konfiguracija nije pronađena: %s", configPath)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("greška pri čitanju konfiguracije: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("greška pri parsiranju YAML-a: %w", err)
	}

	// Učitavanje ENV varijabli
	cfg.AI.Keys.Gemini = os.Getenv("GEMINI_API_KEY")
	cfg.AI.Keys.OpenRouter = os.Getenv("OPENROUTER_API_KEY")
	
	// NOVO: Učitavanje Search ključeva
	// Ako nisu postavljeni, koristimo GEMINI_API_KEY kao fallback za SearchKey, 
	// ali CX (Engine ID) mora biti postavljen.
	cfg.AI.Keys.GoogleSearchKey = os.Getenv("VALTER_SEARCH_KEY")
	if cfg.AI.Keys.GoogleSearchKey == "" {
		cfg.AI.Keys.GoogleSearchKey = cfg.AI.Keys.Gemini
	}
	cfg.AI.Keys.GoogleSearchCX = os.Getenv("VALTER_SEARCH_CX")

	cfg.AI.Provider = os.Getenv("VALTER_PROVIDER")
	if cfg.AI.Provider == "" {
		cfg.AI.Provider = "gemini"
	}

	cfg.AI.Model = os.Getenv("VALTER_MODEL")
	if cfg.AI.Model == "" {
		cfg.AI.Model = "gemini-2.0-flash-lite"
	}

	rpmStr := os.Getenv("VALTER_RPM")
	if rpmStr != "" {
		val, err := strconv.Atoi(rpmStr)
		if err == nil && val > 0 {
			cfg.AI.RPM = val
		} else {
			cfg.AI.RPM = 2
		}
	} else {
		cfg.AI.RPM = 2
	}

	return &cfg, nil
}
