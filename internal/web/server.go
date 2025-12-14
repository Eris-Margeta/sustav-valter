package web

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

// Konfiguracija servera
const (
	Port      = ":8080"
	DocsDir   = "web-dokumentacija"
	Title     = "TEJL // CENTRALNI ARHIV"
)

// StartServer pokreće HTTP server
func StartServer() {
	// Provjera postoji li direktorij
	if _, err := os.Stat(DocsDir); os.IsNotExist(err) {
		style.Typewriter(style.ValterRed, ">> GREŠKA: Direktorij 'web-dokumentacija' nije pronađen.")
		return
	}

	mux := http.NewServeMux()
	
	// Rute
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/view/", handleView)

	style.Header("POKRETANJE WEB ARHIVA")
	style.Typewriter(style.ValterGreen, fmt.Sprintf(">> Server aktivan na: http://localhost%s", Port))
	style.Typewriter(style.ValterFaint, ">> (Pritisni CTRL+C za gašenje)")

	// Otvaranje browsera (pokušaj)
	openBrowser(fmt.Sprintf("http://localhost%s", Port))

	if err := http.ListenAndServe(Port, mux); err != nil {
		log.Fatal(err)
	}
}

// Handler za početnu stranicu (popis datoteka)
func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	files, err := os.ReadDir(DocsDir)
	if err != nil {
		http.Error(w, "Ne mogu čitati arhivu", http.StatusInternalServerError)
		return
	}

	var fileList []string
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".md") {
			fileList = append(fileList, f.Name())
		}
	}

	data := struct {
		Title string
		Files []string
		Now   string
	}{
		Title: Title,
		Files: fileList,
		Now:   time.Now().Format("02.01.2006 15:04"),
	}

	render(w, indexTemplate, data)
}

// Handler za pregled dokumenta
func handleView(w http.ResponseWriter, r *http.Request) {
	filename := strings.TrimPrefix(r.URL.Path, "/view/")
	
	// Sigurnosna provjera (Directory Traversal)
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		http.Error(w, "Zabranjen pristup", http.StatusForbidden)
		return
	}

	path := filepath.Join(DocsDir, filename)
	content, err := os.ReadFile(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Markdown -> HTML
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs
	p := parser.NewWithExtensions(extensions)
	doc := p.Parse(content)

	htmlFlags := html.CommonFlags | html.HrefTargetBlank
	opts := html.RendererOptions{Flags: htmlFlags}
	renderer := html.NewRenderer(opts)
	htmlContent := markdown.Render(doc, renderer)

	data := struct {
		Title    string
		Filename string
		Content  template.HTML
		Now      string
	}{
		Title:    "TEJL // " + filename,
		Filename: filename,
		Content:  template.HTML(htmlContent),
		Now:      time.Now().Format("02.01.2006"),
	}

	render(w, docTemplate, data)
}

func render(w http.ResponseWriter, tmpl string, data any) {
	t, err := template.New("page").Parse(tmpl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	t.Execute(w, data)
}

func openBrowser(url string) {
	// Jednostavan hack za otvaranje na Macu/Linuxu
	// U pravom kodu koristili bismo runtime.GOOS check
	// Ali ovo je dovoljno za "manual first" pristup - user može sam kliknuti link u terminalu
}

// --- HTML TEMPLATE (Brutalist Style) ---
const css = `
<style>
	:root {
		--bg: #E8E6DF; /* Beton Bež */
		--text: #000000;
		--blue: #3A4E63; /* Zavodska Plava */
		--red: #D63215; /* Iskra Crvena */
		--green: #00FF00; /* Terminal Zelena */
		--black: #111111;
	}
	body {
		background-color: var(--bg);
		color: var(--text);
		font-family: 'Courier New', Courier, monospace;
		margin: 0;
		padding: 0;
		line-height: 1.6;
	}
	.container {
		max-width: 900px;
		margin: 40px auto;
		border: 4px solid var(--black);
		background: white;
		box-shadow: 10px 10px 0px var(--blue);
	}
	header {
		background: var(--blue);
		color: white;
		padding: 20px;
		border-bottom: 4px solid var(--black);
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	h1.brand {
		font-family: Helvetica, Arial, sans-serif;
		font-weight: 900;
		text-transform: uppercase;
		margin: 0;
		font-size: 24px;
		letter-spacing: 2px;
	}
	.status-light {
		width: 15px;
		height: 15px;
		background: var(--green);
		border-radius: 50%;
		border: 2px solid white;
		animation: blink 2s infinite;
	}
	nav {
		background: #ddd;
		border-bottom: 4px solid var(--black);
		padding: 10px 20px;
		font-weight: bold;
	}
	nav a { color: var(--blue); text-decoration: none; margin-right: 20px; }
	nav a:hover { background: var(--red); color: white; }
	
	.content { padding: 40px; }
	
	/* Typography */
	h1, h2, h3 {
		font-family: Helvetica, Arial, sans-serif;
		font-weight: bold;
		text-transform: uppercase;
		color: var(--blue);
		border-bottom: 2px solid var(--black);
		padding-bottom: 10px;
	}
	a { color: var(--red); font-weight: bold; text-decoration: none; }
	a:hover { text-decoration: underline; background: #ffff00; }
	
	code { background: #eee; padding: 2px 5px; border: 1px solid #999; }
	pre {
		background: var(--black);
		color: var(--green);
		padding: 15px;
		overflow-x: auto;
		border-left: 10px solid var(--red);
	}
	blockquote {
		border-left: 5px solid var(--red);
		margin: 20px 0;
		padding-left: 20px;
		font-style: italic;
		background: #f9f9f9;
		padding: 10px 20px;
	}

	/* File List Style */
	ul.file-list { list-style: none; padding: 0; }
	ul.file-list li {
		border-bottom: 1px solid #ccc;
		padding: 10px 0;
		display: flex;
		align-items: center;
	}
	ul.file-list li:before { content: ">>"; color: var(--red); margin-right: 10px; font-weight: bold; }
	ul.file-list a { font-size: 18px; color: var(--black); }

	footer {
		background: var(--black);
		color: var(--green);
		padding: 15px;
		text-align: center;
		font-family: monospace;
		border-top: 4px solid var(--black);
	}
	
	@keyframes blink { 0% { opacity: 1; } 50% { opacity: 0.3; } 100% { opacity: 1; } }
</style>
`

const indexTemplate = `
<!DOCTYPE html>
<html>
<head><title>{{.Title}}</title>` + css + `</head>
<body>
<div class="container">
	<header>
		<h1 class="brand">TEJL // ARHIV</h1>
		<div class="status-light"></div>
	</header>
	<nav>
		>> KATALOG DOKUMENATA
	</nav>
	<div class="content">
		<h2>SADRŽAJ MAPE</h2>
		<p>Odaberite dokument za pregled:</p>
		<ul class="file-list">
			{{range .Files}}
			<li><a href="/view/{{.}}">{{.}}</a></li>
			{{end}}
		</ul>
	</div>
	<footer>
		SUSTAV V.A.L.T.E.R. // {{.Now}} // ONLINE
	</footer>
</div>
</body>
</html>
`

const docTemplate = `
<!DOCTYPE html>
<html>
<head><title>{{.Title}}</title>` + css + `</head>
<body>
<div class="container">
	<header>
		<h1 class="brand">TEJL // VIEWER</h1>
		<a href="/" style="color:white; text-decoration:underline;">[ POVRATAK ]</a>
	</header>
	<nav>
		>> DOKUMENT: {{.Filename}}
	</nav>
	<div class="content">
		{{.Content}}
	</div>
	<footer>
		STATUS: RENDERING COMPLETE // {{.Now}}
	</footer>
</div>
</body>
</html>
`
