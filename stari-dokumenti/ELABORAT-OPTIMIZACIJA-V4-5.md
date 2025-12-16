# ELABORAT OPTIMIZACIJE SUSTAVA V.A.L.T.E.R. v4.5
**PREDMET:** Implementacija organskog kolektiva, hijerarhije i psihološkog profiliranja
**DATUM:** 16.12.2025.
**AUTOR:** Glavni Arhitekt (AI) & Rukovoditelj

## 1. NOVA ORGANIZACIJSKA STRUKTURA (HIJERARHIJA)

Sustav više nije ravan. Uvodimo klase dozvola i odgovornosti.

### RAZINA 1: UPRAVA (DIRECTORS & C-LEVEL)
*Imaju apsolutne ovlasti. Zastupaju interese tvrtke. Mogu zapošljavati i otpuštati.*
1.  **GENERALNI DIREKTOR (Human):** Vlasnik.
2.  **CTO (Inženjer Tarik):** Glavni tehnološki strateg. Odlučuje o stacku (Cloud vs Local, React vs Astro).
3.  **HR VODITELJ (Nada):** Brine o ljudima i organizaciji.
4.  **GLAVNI KNJIGOVOĐA (Drugarica Milka):** Financijska kontrola.

### RAZINA 2: MENADŽMENT (MANAGERS)
*Nadziru operativu, delegiraju zadatke, ali odgovaraju Upravi.*
1.  **COO / RUKOVODITELJ (Drug Branimir):** Tvoja desna ruka. Operativni direktor.
2.  **PROJECT MANAGER (Maja - Ž):** Gospodarica mapa. Drži strukturu projekata čistom. Ganja rokove. Stoji između Branimira i radnika.
3.  **ACCOUNT MANAGER (Davor):** Vodi CRM, odnose s klijentima, naplatu i pipeline.
4.  **PR MANAGER (Iva - Ž):** Odnosi s javnošću, mediji, imidž firme.

### RAZINA 3: OPERATIVA (WORKERS)
*Izvršavaju zadatke. Specijalisti.*
1.  **SEKRETARICA (Sanja - Ž):** Osobna asistentica Direktora. Mailovi, podsjetnici.
2.  **UX DIZAJN (Vesna - Ž):** Prva karika developmenta. Logika, wireframe, korisničko iskustvo. Surađuje s Marketingom.
3.  **DEV_FRONTEND (Darko - M):** Astro, Tailwind, CRO, SEO implementacija.
4.  **DEV_BACKEND (Goran - M):** Python, Poetry, Node/Express, REST API, DB.
5.  **DEVOPS (Igor):** Deployment, Docker, Port managment. Kad on kaže "GOTOVO", site je live.
6.  **QA ENGINEER (Elena - Ž):** Testiranje sintakse, logike i layouta. Zadnja linija obrane.
7.  **MARKETING (Denis):** SEO strategija, Ads, Pricing, Trends.
8.  **COPYWRITER (Saša):** Sadržaj.

---

## 2. PSIHOLOGIJA I OSOBNOST (NOVO!)

Svaki agent dobiva novu datoteku: `00_SUSTAV/AGENTI/[IME]/PSIHA.yaml`.

**Struktura PSIHA.yaml:**
```yaml
osobnost:
  karakter: "Ciničan, ali vrhunski stručnjak."
  motivacija: "Želi koristiti najnovije tehnologije."
stavovi:
  prema_direktoru: "Poštuje viziju, ali misli da su rokovi nerealni."
  prema_kolegama: 
    Maja: "Previše me gnjavi s taskovima."
    Vesna: "Daje odlične nacrte."
stanje:
  zadovoljstvo: 85 (0-100)
  stres: 40 (0-100)
  fokus: "Migracija baze podataka"
statistika:
  rijeseni_taskovi: 14
  broj_bugova: 2
```
Agenti će ažurirati ovu datoteku putem alata `update_psychology` nakon bitnih interakcija.

---

## 3. DINAMIČKO PROŠIRENJE (ON-THE-FLY HIRING)

Ako Branimir (ili ti) zatražiš zapošljavanje uloge koja ne postoji u `catalog.go` (npr. "PRAVNIK" ili "VIDEO_EDITOR"), sustav neće vratiti grešku.

**Algoritam:**
1.  `HireAgent("PRAVNIK")` -> Nije u katalogu.
2.  Valter poziva LLM: *"Kreiraj profil za ulogu PRAVNIK. Ime: Domaće. Osobnost: Profesionalna. Sektor: 01_UPRAVA/PRAVNO."*
3.  LLM vraća JSON strukturu.
4.  Sustav kreira agenta i sprema definiciju u `00_SUSTAV/CACHE/custom_catalog.json`.

---

## 4. DETALJAN PLAN KODIRANJA I IMPLEMENTACIJE

Ovo ćemo implementirati u 5 preciznih koraka (fajlova).

### KORAK 1: `internal/genesis/catalog.go` (Definicija Kolektiva)
*   **Akcija:** Proširiti `AgentBlueprint` struct. Dodati polja: `Gender`, `Level` (int), `BaseSkills` (slice), `Personality` (string).
*   **Sadržaj:** Unijeti sve gore navedene ljude (Maja, Vesna, Igor...) s njihovim točnim opisima i vještinama.

### KORAK 2: `internal/genesis/hiring.go` (Logika Rađanja)
*   **Akcija:** Modificirati `HireAgent`.
*   **Logika:**
    1.  Provjeri hard-coded katalog.
    2.  Ako nema, pozovi `kernel.GenerateCustomAgentBlueprint` (trebat će nam pristup Brainu).
    3.  Kreiraj mapu agenta.
    4.  **NOVO:** Kreiraj `PSIHA.yaml` s početnim vrijednostima.
    5.  **NOVO:** Kreiraj `SKILLS.json` (prazan ili s base skillovima).

### KORAK 3: `internal/agents/autonomy.go` (Svijest)
*   **Akcija:** Ažurirati prompt (`GetLivingPrompt`).
*   **Promjena:** U prompt ubaciti sadržaj `PSIHA.yaml`.
    *   Agent mora znati: "Ljut sam na Maju", "Mislim da je Direktor genije".
    *   Dodati hijerarhiju u prompt: "Tvoja šefica je Maja. Moraš slušati nju i Direktora."

### KORAK 4: `internal/tui/dashboard.go` (Novi Tabovi)
*   **F3 (IZVJEŠĆA):** Filtrira prikaz. Prikazuje samo fajlove iz mapa `IZVJESTAJI`, `OUTBOX` ili one koji sadrže `[REPORT]`.
*   **F4 (ARHIVA):** Implementirati `FileExplorer` model. Jednostavna navigacija kroz stablo direktorija.
*   **F5 (ZAPOŠLJENI - NOVO):**
    *   **Lijevo:** Lista imena (Carousel).
    *   **Desno:** Detaljan Viewport. Učitava `DOSJE.yaml`, `PSIHA.yaml` i `SKILLS.json`.
    *   **Prikaz:** Renderira statistiku (Taskovi, Zadovoljstvo) i "Tračeve" (Mišljenja o drugima).

### KORAK 5: `internal/tools/registry.go` i `tools.go`
*   Dodati alat `update_psychology` kojim agenti sami sebi mijenjaju mišljenje i statistiku.
*   Dodati alat `delegate_task` za suradnju (npr. UX šalje task Marketingu).

---

## 5. REDOSLIJED SLANJA KODA

Ako se slažeš, krećem s radom ovim redoslijedom kako bi ovisnosti bile zadovoljene:

1.  `internal/genesis/catalog.go` (Novi podaci su temelj).
2.  `internal/genesis/hiring.go` (Da možemo kreirati te ljude i njihove psihe).
3.  `internal/tui/style.go` (Boje za F5 tab).
4.  `internal/tui/dashboard.go` (Veliki update sučelja).
5.  `internal/agents/autonomy.go` (Da agenti postanu svjesni tko su).
6.  `internal/kernel/brain.go` (Podrška za dinamičko kreiranje).

Potvrdi s **"KRENI"** i šaljem prvi fajl (`catalog.go`) s kompletnim novim timom.
