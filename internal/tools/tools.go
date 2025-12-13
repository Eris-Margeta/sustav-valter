package tools

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// RunDctxAndGetContext koristi napredni dctx paket za skeniranje sustava.
// Pamti stanje u 00_SUSTAV/CACHE kako bi uštedio tokene ako nema promjena.
func RunDctxAndGetContext(rootPath string) (string, string, bool, error) {
	style.SystemLog("DCTX", "Pokrećem vizualno skeniranje sektora...")

	result, err := dctx.Run(rootPath)
	if err != nil {
		return "", "", false, fmt.Errorf("greška u modulu vida (dctx): %w", err)
	}

	// Ako se ništa nije promijenilo od zadnjeg puta, vraćamo "cached" signal
	if !result.HasChanged {
		style.SystemLog("DCTX", fmt.Sprintf("Stanje nepromijenjeno (%s). Štedim resurse.", result.Version))
		// Vraćamo placeholder poruku umjesto punog sadržaja
		msg := fmt.Sprintf("(Sustav Valter: Stanje datotečnog sustava je nepromijenjeno od verzije %s. Koristi prethodno učitano znanje.)", result.Version)
		return msg, result.Version, true, nil
	}

	style.SystemLog("DCTX", fmt.Sprintf("Detektirana promjena. Nova verzija: %s", result.Version))
	return result.Content, result.Version, false, nil
}

// WriteFile zapisuje sadržaj u datoteku. Ako direktorij ne postoji, kreira ga.
// Ovo je glavna metoda kojom Valter stvara dokumente, izvještaje i kod.
func WriteFile(path string, content string) (string, error) {
	// Sigurnosna provjera: Ne dopusti pisanje izvan root-a (jednostavna zaštita)
	if strings.Contains(path, "..") {
		return "", fmt.Errorf("sigurnosni protokol: zabranjeno korištenje '..' u putanji")
	}

	// Kreiraj direktorij ako ne postoji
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

// RunShellCommand izvršava bash naredbu.
// Koristi se za sistemske operacije, git, provjeru statusa servisa itd.
func RunShellCommand(command string) (string, error) {
	style.SystemLog("SHELL", fmt.Sprintf("Izvršavam nalog: %s", command))

	// Koristimo 'bash -c' za izvršavanje
	cmd := exec.Command("bash", "-c", command)

	// Hvatamo output
	output, err := cmd.CombinedOutput()
	result := string(output)

	if err != nil {
		// Vraćamo output čak i ako je greška, da AI vidi što je pošlo po zlu (stderr)
		return fmt.Sprintf("Greška pri izvršavanju: %v\nOutput:\n%s", err, result), nil
	}

	// Skrati output ako je predug da ne zagušimo kontekst
	if len(result) > 4000 {
		result = result[:4000] + "\n... [OUTPUT SKRAĆEN RAD UŠTEDE RESURSA] ..."
	}

	if strings.TrimSpace(result) == "" {
		result = "[Komanda izvršena uspješno, nema ispisa]"
	}

	return result, nil
}
