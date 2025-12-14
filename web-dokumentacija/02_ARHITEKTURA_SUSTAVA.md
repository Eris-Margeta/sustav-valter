# ARHITEKTURA SUSTAVA V.A.L.T.E.R.

**PREDMET:** Tehnički ustroj digitalne organizacije
**KLASA:** 002-01/25-ARHITEKTURA
**VERZIJA:** 2.1.0

---

## I. HIJERARHIJA I ORGANIZACIJA

Sustav nije "ravan" (flat). Postoji stroga zapovjedna linija.

### 1. Vrhovno Zapovjedništvo
*   **GENERALNI DIREKTOR (Human/Korisnik):**
    *   Jedini entitet s pravom veta.
    *   Inicira strateške ciljeve ("Otvori firmu", "Povećaj prodaju").
    *   Odobrava zapošljavanje novih agenata.

### 2. Uprava (Management)
*   **RUKOVODITELJ (Agent: Drug Branimir):**
    *   **Uloga:** Chief Operating Officer (COO).
    *   **Zadaća:** Prevoditi želje Direktora u konkretne zadatke za radnike.
    *   **Ovlasti:** Nadzor svih sektora, predlaganje zapošljavanja (`hire_agent`), sazivanje kolegija.

### 3. Operativni Sektori (Radnička Klasa)
Agenti se ne stvaraju nasumično. Oni se biraju iz **Sistemskog Kataloga (DNK)**.
Trenutno definirane uloge u katalogu:

*   **SEKTOR FINANCIJE (02_FINANCIJE):**
    *   *Glavni Knjigovođa:* Fiskalna odgovornost, porezi, plaće.
*   **SEKTOR MARKETING (03_KOMUNIKACIJA/MARKETING):**
    *   *Direktor Marketinga:* Strategija.
    *   *Copywriter:* Pisanje sadržaja.
*   **SEKTOR TEHNIKA (04_TEHNIKA):**
    *   *Senior Backend Dev:* Kodiranje infrastrukture.
    *   *Frontend Dev:* Izrada sučelja.
    *   *Podatkovni Analitičar:* Obrada podataka.
*   **SEKTOR UPRAVA (01_UPRAVA):**
    *   *HR Voditelj:* Praćenje opterećenja agenata.
    *   *Tajnica:* Administracija i sortiranje pošte.

---

## II. KOGNITIVNA MATRICA (KAKO SUSTAV RAZMIŠLJA)

Valter koristi **ReAct (Reasoning + Acting)** petlju s perzistentnom memorijom.

### 1. Percepcija (Ulaz)
*   **DCTX (Directory Context):** Agent "vidi" datoteke u svom folderu.
*   **Google Search (Oči):** Agent vidi vanjski svijet (zakone, cijene, vijesti).

### 2. Razmišljanje (Proces)
*   **LLM (Gemini):** Analizira ulaz i odlučuje koji alat koristiti.
*   **Checkpointing:** Svaki korak razmišljanja se zapisuje u `brain_state.json`. Ako se server ugasi usred posla, Valter nastavlja točno gdje je stao kad se ponovno upali.

### 3. Djelovanje (Izlaz)
*   **Shell Executor (Ruke):** Izvršavanje Bash/Python skripti.
*   **File I/O:** Pisanje izvještaja i koda.
*   **Hiring:** Kreiranje novih agenata.

---

## III. CIKLUS AUTONOMNOG UČENJA

Ovo je mehanizam kojim agenti postaju stručnjaci bez intervencije programera.

1.  **Tabula Rasa:** Novi agent (npr. Analitičar) se rađa "prazan". Ima samo osnovnu instrukciju ("Ti si analitičar").
2.  **Akvizicija Znanja:** Analitičar dobiva zadatak. Koristi `google_search` da pronađe metodologiju.
3.  **Izrada Alata (Tooling):**
    *   Analitičar piše Python skriptu za analizu podataka.
    *   **SIGURNOST:** Skripta se sprema u `ALATI/` i vrti unutar izoliranog `venv` okruženja.
4.  **Kristalizacija:** Uspješna procedura se zapisuje u `MEMORIJA/UPUTE.md`.
5.  **Ponovljivost:** Sljedeći put Analitičar ne traži na Googleu, već koristi svoj alat.

---

## IV. PROTOKOL ORGANSKOG RASTA

Tvrtka raste sukladno potrebama.

1.  **Monitoring:** Branimir (ili HR Voditelj) prati opterećenje.
2.  **Zahtjev:** Branimir šalje poruku Direktoru: *"Sektor prodaje ne stiže obraditi upite. Predlažem zapošljavanje Agenta: PRODAJA."*
3.  **Odobrenje:** Direktor odgovara: *"Zaposli."*
4.  **Ekspanzija:** Sustav poziva `genesis.HireAgent("PRODAJA")`.
    *   Kreira se folder `03_KOMUNIKACIJA/PRODAJA`.
    *   Kreira se dosje.
    *   Novi agent se pojavljuje na TUI dashboardu.

---

**NAPOMENA:** Ova arhitektura osigurava da je Valter teoretski vječan. Dok god ima struje i pristupa disku, on pamti, uči i raste.
