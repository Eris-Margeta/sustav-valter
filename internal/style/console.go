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

// Typewriter ispisuje tekst slovo po slovo kao stari terminal
func Typewriter(c *color.Color, text string) {
	// Malo brže kucanje da ne bude dosadno, ali osjetno
	delay := 15 * time.Millisecond
	
	c.Set()
	for _, char := range text {
		fmt.Printf("%c", char)
		time.Sleep(delay)
	}
	color.Unset()
	fmt.Println() // Novi red na kraju
}

// SystemLog ispisuje tehničke poruke
func SystemLog(tag string, message string) {
	timestamp := time.Now().Format("15:04:05")
	fmt.Printf("[%s] ", timestamp)
	ValterYellow.Printf("[%s] ", tag)
	fmt.Printf("%s\n", message)
}

// Header ispisuje veliko zaglavlje
func Header(title string) {
	fmt.Println()
	ValterCyan.Println("==================================================")
	ValterCyan.Printf("   :: %s ::\n", title)
	ValterCyan.Println("==================================================")
	fmt.Println()
}
