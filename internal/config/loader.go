package config

import (
	"fmt"
	"os"
	"path/filepath"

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
		RPM         int     `yaml:"rpm"`
		DailyBudget float64 `yaml:"daily_budget"`
	} `yaml:"limits"`

	// Ovi podaci ne dolaze iz YAML-a, već iz okoline (ENV)
	APIKeys struct {
		Gemini     string
		OpenRouter string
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

	// 3. Učitavanje tajni iz sistemskih varijabli (zshrc/bashrc)
	// Korisnik mora imati export GEMINI_API_KEY="..." u svom shellu
	cfg.APIKeys.Gemini = os.Getenv("GEMINI_API_KEY")
	cfg.APIKeys.OpenRouter = os.Getenv("OPENROUTER_API_KEY")

	if cfg.APIKeys.Gemini == "" && cfg.APIKeys.OpenRouter == "" {
		return &cfg, fmt.Errorf("UPOZORENJE: Nisu pronađeni API ključevi u sistemskim varijablama (GEMINI_API_KEY ili OPENROUTER_API_KEY)")
	}

	return &cfg, nil
}
