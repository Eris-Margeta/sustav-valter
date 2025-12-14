package style

import (
	"fmt"
	"time"

	"github.com/fatih/color"
)

// Definiramo boje sustava
var (
	ValterCyan   = color.New(color.FgCyan, color.Bold)
	ValterGreen  = color.New(color.FgGreen) // Terminal zelena
	ValterRed    = color.New(color.FgRed, color.Bold)
	ValterYellow = color.New(color.FgYellow)
	ValterFaint  = color.New(color.FgWhite, color.Faint)
)

// LogHandler je funkcija koja preuzima logove umjesto printanja.
// U Daemon modu, ovo će biti spojeno na Monitor.
var LogHandler func(tag, msg string)

// Typewriter ispisuje tekst slovo po slovo kao stari terminal
func Typewriter(c *color.Color, text string) {
	// Ako je postavljen LogHandler (znači da smo u TUI modu),
	// ne želimo typewriter efekt jer bi razbio grafiku.
	// Umjesto toga samo šaljemo poruku u log.
	if LogHandler != nil {
		LogHandler("INFO", text)
		return
	}

	delay := 15 * time.Millisecond
	
	c.Set()
	for _, char := range text {
		fmt.Printf("%c", char)
		time.Sleep(delay)
	}
	color.Unset()
	fmt.Println() 
}

// SystemLog ispisuje tehničke poruke
func SystemLog(tag string, message string) {
	// CRITICAL: Ako je TUI aktivan, šalji log njemu, ne na stdout!
	if LogHandler != nil {
		LogHandler(tag, message)
		return
	}

	// Standardni CLI ispis (za 'valter status' ili 'valter sastanak')
	timestamp := time.Now().Format("15:04:05")
	fmt.Printf("[%s] ", timestamp)
	ValterYellow.Printf("[%s] ", tag)
	fmt.Printf("%s\n", message)
}

// Header ispisuje veliko zaglavlje
func Header(title string) {
	if LogHandler != nil {
		return // U TUI modu ne ispisujemo headere
	}
	fmt.Println()
	ValterCyan.Println("==================================================")
	ValterCyan.Printf("   :: %s ::\n", title)
	ValterCyan.Println("==================================================")
	fmt.Println()
}
