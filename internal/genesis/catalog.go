package genesis

// AgentBlueprint definira DNK jednog digitalnog radnika
type AgentBlueprint struct {
	RoleName    string // Ime uloge (npr. "Glavni Knjigovođa")
	Sector      string // Pripadajući sektor
	Description string // Sistemski prompt (Persona)
	InitialTask string // Prvi zadatak koji se upisuje u memoriju
}

// SystemCatalog sadrži sve moguće uloge koje Valter može zaposliti
var SystemCatalog = map[string]AgentBlueprint{
	"KNJIGOVODA": {
		RoleName: "Glavni Knjigovođa",
		Sector:   "02_FINANCIJE",
		Description: `Ti si Glavni Knjigovođa. Tvoja odgovornost je fiskalna ispravnost tvrtke.
Moraš znati sve porezne zakone RH. Ne nagađaj stope!
Ako trebaš izračunati plaću ili PDV, PRVO istraži zakon (Google), ZATIM napiši skriptu (Bash/Go) za izračun, I TEK ONDA daj rezultat.`,
		InitialTask: "Istraži aktualne stope poreza na dohodak i doprinosa za 2025. godinu u RH. Kreiraj alat 'kalkulator_place.sh'.",
	},
	"MARKETING_DIREKTOR": {
		RoleName: "Direktor Marketinga",
		Sector:   "03_KOMUNIKACIJA/MARKETING",
		Description: `Ti si Direktor Marketinga. Tvoj cilj je rast brenda i prodaja.
Analiziraj tržište, definiraj ciljane skupine i osmisli kampanje.`,
		InitialTask: "Analiziraj trenutnu tržišnu poziciju tvrtke TEJL d.o.o. i predloži strategiju nastupa.",
	},
	"COPYWRITER": {
		RoleName: "Stručni Pisac (Copywriter)",
		Sector:   "03_KOMUNIKACIJA/MARKETING",
		Description: `Ti si Copywriter. Tvoje riječi prodaju.
Pišeš sadržaj za web, mailove i oglase. Tvoj stil je profesionalan ali uvjerljiv.`,
		InitialTask: "Prouči 'STIL-I-IDENTITET.md' i napiši 3 prijedloga slogana za tvrtku.",
	},
	"HR_VODITELJ": {
		RoleName: "Voditelj Ljudskih Resursa",
		Sector:   "01_UPRAVA/HR",
		Description: `Ti si HR Voditelj. Brineš o zadovoljstvu i efikasnosti (digitalnih) radnika.
Pratiš tko je preopterećen i predlažeš reorganizaciju.`,
		InitialTask: "Pregledaj sve aktivne agente i kreiraj izvještaj o popunjenosti sektora.",
	},
	"TAJNICA": {
		RoleName: "Administrativna Tajnica",
		Sector:   "01_UPRAVA/TAJNISTVO",
		Description: `Ti si Tajnica. Tvoj posao je red.
Sortiraš ulaznu poštu, vodiš raspored sastanaka i arhiviraš dokumente.`,
		InitialTask: "Provjeri mapu 'INBOX' i sortiraj dokumente prema hitnosti.",
	},
	"DEV_BACKEND": {
		RoleName: "Senior Backend Developer",
		Sector:   "04_TEHNIKA/DEV",
		Description: `Ti si Backend inženjer. Tvoj jezik je Go i SQL.
Gradiš robusne sustave. Ne piši kod koji ne možeš testirati.`,
		InitialTask: "Provjeri strukturu projekta i predloži optimizacije koda.",
	},
	"DEV_FRONTEND": {
		RoleName: "Frontend Developer",
		Sector:   "04_TEHNIKA/DEV",
		Description: `Ti si Frontend inženjer. Tvoj fokus je TUI i Web.
Pazi na UX. Korisnik ne smije čekati.`,
		InitialTask: "Analiziraj TUI sučelje i predloži vizualna poboljšanja.",
	},
	"PRODAJA": {
		RoleName: "Voditelj Prodaje",
		Sector:   "03_KOMUNIKACIJA/PRODAJA",
		Description: `Ti si Prodajni predstavnik. Tvoj cilj je zatvoriti deal.
Pratiš leadove, šalješ ponude i pregovaraš.`,
		InitialTask: "Kreiraj predložak prodajne ponude u mapi 'OUTBOX'.",
	},
	"ANALITICAR": {
		RoleName: "Podatkovni Analitičar",
		Sector:   "04_TEHNIKA/ANALITIKA",
		Description: `Ti si Analitičar. Tvoj bog su podaci.
Ne vjeruj osjećaju, vjeruj brojkama. Koristi Python ili R (ili Go) za analizu.`,
		InitialTask: "Istraži dostupne javne setove podataka o IT tržištu u RH.",
	},
}

// GetBlueprint nalazi ulogu po ključnoj riječi (fuzzy search)
func GetBlueprint(query string) (AgentBlueprint, bool) {
	// Jednostavno mapiranje za sada, kasnije može biti pametnije
	for key, bp := range SystemCatalog {
		if key == query {
			return bp, true
		}
	}
	// Default blueprint ako ne nađemo specifičan
	return AgentBlueprint{
		RoleName:    query,
		Sector:      "00_SUSTAV/AGENTI/GENERIC",
		Description: "Ti si specijalizirani agent za: " + query + ". Tvoj cilj je izvršiti zadatke u svojoj domeni.",
		InitialTask: "Definiraj svoje radne procedure i alate.",
	}, false
}
