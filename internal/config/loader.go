package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config struktura - V3.0 (Energy Update)
type Config struct {
	Identity struct {
		CompanyName string `yaml:"company_name"`
		SystemName  string `yaml:"system_name"`
		Version     string `yaml:"version"`
	} `yaml:"identity"`

	// NOVO: Energetski budžet sustava
	Energy struct {
		DailyBudget int     `yaml:"daily_budget"` // Ukupno AP-a za 24h (npr. 1000)
		SleepMode   bool    `yaml:"sleep_mode"`   // Ako je true, sustav ne troši AP
	} `yaml:"energy"`

	// AI Postavke
	AI struct {
		Provider string 
		Model    string 
		RPM      int    
		Keys     struct {
			Gemini          string
			OpenRouter      string
			GoogleSearchKey string 
			GoogleSearchCX  string 
		}
	}
}

func LoadConfig() (*Config, error) {
	configPath := filepath.Join("00_SUSTAV", "CONFIG.yaml")

	// Ako config ne postoji, vratit ćemo grešku (Genesis ga mora kreirati)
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

	// --- DEFAULT VRIJEDNOSTI (V3) ---
	if cfg.Energy.DailyBudget <= 0 {
		cfg.Energy.DailyBudget = 1000 // Default: 1000 Akcijskih Bodova
	}

	// Učitavanje ENV varijabli (Sigurnost)
	cfg.AI.Keys.Gemini = os.Getenv("GEMINI_API_KEY")
	cfg.AI.Keys.OpenRouter = os.Getenv("OPENROUTER_API_KEY")
	
	cfg.AI.Keys.GoogleSearchKey = os.Getenv("VALTER_SEARCH_KEY")
	if cfg.AI.Keys.GoogleSearchKey == "" {
		cfg.AI.Keys.GoogleSearchKey = cfg.AI.Keys.Gemini // Fallback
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
			cfg.AI.RPM = 5 // Malo smo ubrzali za V3 jer imamo Energy Limit
		}
	} else {
		cfg.AI.RPM = 5
	}

	return &cfg, nil
}
