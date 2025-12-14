# ARHITEKTURA SUSTAVA V.A.L.T.E.R.

**PREDMET:** Tehnički ustroj digitalne organizacije
**VERZIJA:** 2.1.0 (Autonomija)

---

## I. ORGANIZACIJSKA STRUKTURA (HIJERARHIJA)

Sustav oponaša stvarnu korporativnu strukturu tvrtke TEJL. Agenti su grupirani u odjele (Sektore).

### 1. VRHOVNO ZAPOVJEDNIŠTVO
*   **GENERALNI DIREKTOR (Human/Korisnik):**
    *   Vrhovni autoritet. Donosi samo strateške odluke "DA/NE".
    *   Odobrava financijske transakcije (Likvidator).
    *   Odobrava zapošljavanje novih agenata.
    *   Komunicira isključivo s Upravom.

### 2. UPRAVA (MANAGEMENT)
*   **Agent: Drug Branimir (COO / Rukovoditelj):**
    *   Prati stanje svih sektora.
    *   Delegira zadatke nižim agentima.
    *   **Detekcija Kadrova:** Branimir samostalno detektira potrebu za širenjem.
        *   *Primjer:* "Opseg posla u marketingu je porastao za 300%. Predlažem zapošljavanje Tehničara za marketing." -> Šalje zahtjev Direktoru.

### 3. OPERATIVNI SEKTORI
Agenti unutar sektora imaju svoje specijalizacije.

*   **SEKTOR FINANCIJE:**
    *   **Glavni Knjigovođa (Milka):** Odgovorna za bilancu, poreze i komunikaciju sa zakonom.
    *   **Referent Plaća:** Specijalist za obračun (Sub-agent).
*   **SEKTOR MARKETING:**
    *   **Direktor Marketinga:** Strategija, branding.
    *   **Tehničar za Marketing:** Izvedba (Ads, Social, Analytics).
*   **SEKTOR TEHNIKA:**
    *   **Glavni Inženjer:** Arhitektura sustava, serveri.
    *   **Developer:** Pisanje koda.

---

## II. CIKLUS AUTONOMNOG UČENJA (SELF-TOOLING)

Ovo je temelj V.A.L.T.E.R. 2.0 filozofije.
Mi ne programiramo znanje u agente. **Agenti sami stvaraju svoje znanje i alate.**

### Primjer: Obračun Plaće
Scenarij: Direktor zaposli novog agenta "Knjigovođa", ali sustav nema funkciju `CalculateSalary()`.

1.  **Istraživanje (Google Search Grounding):**
    *   Knjigovođa dobiva zadatak: "Obračunaj plaću za 2025."
    *   Knjigovođa koristi alat `google_search`: *"Izračun plaće Hrvatska 2025 porezne stope zakon"*.
    *   Dohvaća stope: Mirovinsko I (15%), Mirovinsko II (5%), Porez na dohodak (20/30%), Osobni odbitak (600€).

2.  **Izrada Alata (Scripting):**
    *   Knjigovođa ne računa "u glavi" (zbog halucinacija).
    *   Knjigovođa koristi alat `write_file` da napiše Bash ili Go skriptu: `internal/agents/finance/tools/calc_salary.go`.
    *   Skripta sadrži formule koje je upravo naučila.

3.  **Verifikacija i Pohrana (Znanje):**
    *   Knjigovođa pokreće skriptu pomoću `run_shell_command` s testnim podacima.
    *   Ako je rezultat točan, sprema proceduru u `99_ZNANJE/PROCEDURE/OBRACUN_PLACE.md`.

4.  **Buduća Upotreba:**
    *   Sljedeći mjesec, Knjigovođa ne traži zakon ponovno. Ona čita `OBRACUN_PLACE.md` i pokreće svoju gotovu skriptu.

**ZAKLJUČAK:** Agenti su programeri vlastitih alata.

---

## III. KOMUNIKACIJA (H-A-H PROTOKOL)

**H-A-H (Human-Agent-Hybrid)** je asinkroni protokol komunikacije putem datoteka.

*   **Medij:** Markdown datoteke (`KANAL_UPRAVA.md`).
*   **Proces:** Daemon prati promjene. Nema instant chata.
*   **Struktura:**
    ```text
    DATUM: 14.12.2025
    POŠILJATELJ: Drug Branimir
    PREDMET: Izvještaj

    Druže direktore, sukladno Vašem nalogu, Milka je kreirala alat za plaće.
    Izračun je spreman u mapi ZA_ODOBRENJE.

    ODGOVOR (Direktor): <Ovdje vi pišete>
    ```

---

## IV. TEHNOLOŠKI STACK

*   **Jezgra:** Go (Golang) v1.25.
*   **AI Mozak:** Google Gemini (Primarni) / OpenRouter (Sekundarni).
*   **Memorija:** Datotečni sustav (Txt, Md, Yaml).
*   **Percepcija:** `dctx` (Directory Context Scanner) + `google_search` (Web).
*   **Sučelje:** TUI (Terminal User Interface) s estetikom 80-ih.
