package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config struktura koja mapira YAML datoteku i ENV varijable
type Config struct {
	Identity struct {
		CompanyName string `yaml:"company_name"`
		SystemName  string `yaml:"system_name"`
		Version     string `yaml:"version"`
	} `yaml:"identity"`

	Limits struct {
		DailyBudget float64 `yaml:"daily_budget"`
	} `yaml:"limits"`

	// Dinamičke postavke iz ENV varijabli (nisu u YAML-u)
	AI struct {
		Provider string // VALTER_PROVIDER
		Model    string // VALTER_MODEL
		RPM      int    // VALTER_RPM
		Keys     struct {
			Gemini     string
			OpenRouter string
		}
	}
}

// LoadConfig učitava konfiguraciju iz radnog direktorija
// Pretpostavlja da se nalazimo u rootu projekta (gdje je TEJL_HQ)
func LoadConfig() (*Config, error) {
	// 1. Putanja do config fajla
	configPath := filepath.Join("00_SUSTAV", "CONFIG.yaml")

	// Provjera postoji li fajl (Valter mora biti u rootu tvrtke da bi radio)
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("konfiguracijska datoteka nije pronađena: %s (Jeste li u rootu tvrtke?)", configPath)
	}

	// 2. Čitanje YAML-a
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("greška pri čitanju konfiguracije: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("greška pri parsiranju YAML-a: %w", err)
	}

	// 3. Učitavanje tajni i postavki iz sistemskih varijabli (zshrc/bashrc)
	
	// API Ključevi
	cfg.AI.Keys.Gemini = os.Getenv("GEMINI_API_KEY")
	cfg.AI.Keys.OpenRouter = os.Getenv("OPENROUTER_API_KEY")

	// Provider (Default: gemini)
	cfg.AI.Provider = os.Getenv("VALTER_PROVIDER")
	if cfg.AI.Provider == "" {
		cfg.AI.Provider = "gemini"
	}

	// Model (Default: gemini-2.0-flash-lite zbog stabilnosti)
	cfg.AI.Model = os.Getenv("VALTER_MODEL")
	if cfg.AI.Model == "" {
		cfg.AI.Model = "gemini-2.0-flash-lite"
	}

	// RPM (Rate Limit) - Default: 2
	rpmStr := os.Getenv("VALTER_RPM")
	if rpmStr != "" {
		val, err := strconv.Atoi(rpmStr)
		if err == nil && val > 0 {
			cfg.AI.RPM = val
		} else {
			cfg.AI.RPM = 2 // Fallback ako je unos neispravan
		}
	} else {
		cfg.AI.RPM = 2 // Default conservative limit
	}

	if cfg.AI.Keys.Gemini == "" && cfg.AI.Keys.OpenRouter == "" {
		return &cfg, fmt.Errorf("UPOZORENJE: Nisu pronađeni API ključevi u sistemskim varijablama (GEMINI_API_KEY ili OPENROUTER_API_KEY)")
	}

	return &cfg, nil
}
