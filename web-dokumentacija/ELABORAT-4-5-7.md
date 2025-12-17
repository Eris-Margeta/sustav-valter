Savršeno. **Instinkti** su karika koja nedostaje.

Sada imamo kompletnu sliku:
1.  **Tijelo** (Kod, Alati)
2.  **Mozak** (LLM, Centralni PM Sustav)
3.  **Karakter** (Instinkti, Psihološki profil)

Ugradit ćemo "Instinkte" kao novo polje u `AgentBlueprint` (Katalog), tako da svaki agent od rođenja zna svoja "zlatna pravila" ponašanja.

Evo **FINALNOG, SVEOBUHVATNOG ELABORATA** za verziju 4.5.7.

***

# ELABORAT OPTIMIZACIJE SUSTAVA V.A.L.T.E.R. v4.5.7 (FINAL)

**PREDMET:** Implementacija Centralnog PM-a, Živih Instinkata i Hardverske Naplate Energije
**DATUM:** 17.12.2025.
**AUTOR:** Glavni Arhitekt
**STATUS:** SPREMAN ZA IMPLEMENTACIJU (ZAKLJUČANO)

## 1. DIJAGNOZA STANJA (V4.5.6 -> V4.5.7)

Sustav je funkcionalan ali "divlji". Agenti su reaktivni umjesto proaktivni, gube se u moru datoteka, haluciniraju okolinu (OS/Valuta) i troše resurse na krive pretpostavke.

### Ključni problemi koji se rješavaju:
1.  **Anarhija Zadataka:** Nedostatak centralnog registra dovodi do dupliciranja i kaosa.
2.  **Nedostatak Instinkta:** Agenti ne znaju "kako mi radimo stvari" (npr. lokalno vs cloud, HR zakoni vs općeniti).
3.  **Jezična Konfuzija:** Pretražuju hrvatske zakone na engleskom.
4.  **Curenje Energije:** Naplata nije vezana uz stvarni trošak.
5.  **UI Bugovi:** Statusi se ne prikazuju ispravno, poruke su odrezane.

---

## 2. PLAN ARHITEKTURE (NOVI TEMELJI)

### A. Centralni Projektni Menadžment (PM Modul)
Umjesto `.md` datoteka, uvodimo **JSON Bazu Stanja** (`00_SUSTAV/STATE/projects.json`).
*   **Hijerarhija:** Projekt -> Zadatak -> Podzadatak.
*   **Protokol:** Prije nego agent išta radi, **MORA** provjeriti PM ploču.
*   **Novi Alati:** `pm_create`, `pm_update`, `pm_list`.

### B. Sustav "Instinkata" (Katalog DNK)
U `SystemCatalog` dodajemo polje `Instincts`. To su "tvrdokodirana pravila ponašanja" koja se ubrizgavaju u sistemski prompt.

**Definirani Instinkti (Primjeri za implementaciju):**
*   **SVI AGENTI (Univerzalni Instinkt):**
    *   *Jezik:* "Za lokalne/pravne stvari (zakoni, cijene) koristi **HRVATSKI**. Za tehničku dokumentaciju koristi **ENGLESKI**."
    *   *Okolina:* "Nikad ne pretpostavljaj OS. Prvo provjeri (`uname -a`)."
*   **KNJIGOVODA:**
    *   "Prvo nauči trenutni porezni zakon (NN) i valutu (EUR)."
    *   "Traži od direktora: djeca, uzdržavani članovi, prebivalište (prirez/porez)."
    *   "Cilj: Maksimizacija neoporezivih isplata."
*   **DEVELOPERI (Backend/Frontend/DevOps):**
    *   "Stack: Lokalno i jednostavno (SQLite/Postgres Local) > Cloud (AWS/Azure). Osim ako se ne traži drugačije."
    *   "File Naming: `snake_case` za backend, `kebab-case` za frontend."
    *   "Permission: Nikad ne instaliraj globalno (`npm -g`). Koristi lokalne verzije."
*   **COO (Rukovoditelj):**
    *   "Prvi korak nije zapošljavanje, nego **Strategija**. Ispitaj direktora o viziji prije akcije."

### C. Energetska Disciplina (Provider Level)
*   Izbacujemo logiku naplate iz "misli".
*   Naplata se vrši **atomski** u trenutku slanja HTTP zahtjeva prema AI provideru.
*   **Formula:** 1 Zahtjev = 1 AP.

### D. UX i UI Stabilizacija
*   Povezivanje `RoleID` s prikazom u TUI-ju (rješenje za "Učitavanje...").
*   Povećanje buffera za čitanje dugačkih poruka.
*   Kreiranje foldera `MISLI` za odvajanje internih monologa od službenih izvještaja.

---

## 3. MAPA PUTA (IMPLEMENTACIJA PO DATOTEKAMA)

Izvodit ćemo izmjene ovim redoslijedom kako bismo osigurali stabilnost.

**FAZA 1: Temelji (PM i Energija)**
1.  `internal/world/types.go` (PM Strukture, Cjenik).
2.  `internal/world/pm.go` (**NOVO**: Logika PM sustava).
3.  `internal/providers/gemini.go` (Hardverska naplata energije).
4.  `internal/kernel/brain.go` (Čišćenje stare logike).

**FAZA 2: Alati i Katalog (Instinkti)**
5.  `internal/tools/registry.go` (Dodavanje PM alata u definicije).
6.  `internal/tools/pm_tools.go` (**NOVO**: Implementacija PM alata).
7.  `internal/genesis/catalog.go` (**KLJUČNO**: Dodavanje polja `Instincts` i definicija za svaku ulogu).
8.  `internal/genesis/hiring.go` (Kreiranje foldera `MISLI` i `STATE`).

**FAZA 3: Svijest (Agenti i UI)**
9.  `internal/agents/prompts.go` (Logika za OS detekciju, jezik pretrage i korištenje Instinkata).
10. `internal/agents/autonomy.go` (Injekcija instinkata u prompt i popravak UI ID-a).
11. `internal/tui/dashboard.go` (UI fix za prikaz statusa).
12. `internal/tools/channel_ops.go` (Povećanje chat buffera).

---

S ovim planom V.A.L.T.E.R. postaje ozbiljan poslovni sustav.

Potvrdite s **"KRENI"** i počet ću slati kod, datoteku po datoteku, točno po ovom redoslijedu.
