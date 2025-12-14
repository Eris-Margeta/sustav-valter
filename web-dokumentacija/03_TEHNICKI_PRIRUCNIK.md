# UPUTE ZA RAZVOJ I STANDARDIZACIJU (DEV GUIDE)

**CILJNA SKUPINA:** Inženjeri održavanja sustava
**VERZIJA:** 2.1.0

---

## I. PROTOKOL ČITANJA KONTEKSTA (DCTX)

Sustav koristi specijalizirani alat `dctx` (Directory Context) za "gledanje" datoteka.
Ovo je **KRITIČNO** za ispravan rad AI modela.

### 🛑 PROBLEM (Halucinacija Formata)
AI modeli često brkaju **Ulazni Format** (kako im mi šaljemo podatke) s **Izlaznim Formatom** (kako oni trebaju pisati kod).
Ulazni format koristi XML tagove poput `<FILE_CONTENT_START ID="F009">`.

### ✅ RJEŠENJE (Pravila za AI)
Kada AI piše kod, **NE SMIJE** koristiti `dctx` tagove.
Mora vratiti samo čisti kod ili koristiti alat `write_file`.

**Ispravan format odgovora AI-a:**
> **File:** `internal/monitor/monitor.go`
> ```go
> package monitor
> ... (cijeli kod) ...
> ```

---

## II. ALATI I MOGUĆNOSTI AGENATA (TOOLING)

Agenti nisu samo tekstualni procesori. Oni imaju **RUKE i OČI**.

### 1. Web Search (Google Gemini Grounding)
Koristimo službeni **Google Search Grounding** putem Gemini API-ja.
*   **Dokumentacija:** [ai.google.dev/gemini-api/docs/google-search](https://ai.google.dev/gemini-api/docs/google-search)
*   **Implementacija:** Agentu se daje alat `google_search`.
*   **Svrha:**
    *   Knjigovođa traži porezne stope.
    *   Marketing istražuje trendove.
    *   Uprava traži zakonske regulative.

### 2. Shell Command Executor
Agenti imaju mogućnost izvršavanja bash naredbi (`run_shell_command`).
*   **Ograničenje:** Agent smije operirati **isključivo** unutar svog radnog direktorija ili `/tmp` foldera.
*   **Autonomno programiranje:** Agenti koriste ovaj alat da pišu i testiraju vlastite skripte (npr. `calc_salary.sh`) koje postaju trajni alati tvrtke.

### 3. Filesystem Operations
*   `read_file`: Čitanje sadržaja (Agent ne dobiva cijeli projekt u prompt, nego mora tražiti file po file radi štednje tokena).
*   `write_file`: Pisanje/Kreiranje datoteka.
*   `list_dir`: Pregled direktorija.

---

## III. PRAVILA KODIRANJA (GOLANG)

1.  **Verzija:** Go 1.25+
2.  **Arhitektura:** Modularni monolit.
    *   `/internal/kernel` - Mozak i orkestracija.
    *   `/internal/tools` - Implementacija alata (Search, Shell).
    *   `/internal/agents` - Promptovi i definicije persona.
3.  **Error Handling:**
    *   Greške su "Zastoji u proizvodnji". Moraju biti deskriptivne.
    *   Koristiti `fmt.Errorf("kontekst greške: %w", err)`.
4.  **Stil:**
    *   **Imenovanje:** Jasna engleska imena (`CalculateSalary`, `RunMeeting`).
    *   **Komentari:** Objasniti *zašto*, ne *kako*.

---

## IV. PERZISTENCIJA (FILESYSTEM DB)

Sve je na disku. Nemamo SQL bazu.
*   **Konfiguracija:** `00_SUSTAV/CONFIG.yaml`
*   **Stanja agenata:** `00_SUSTAV/AGENTI/[IME]/STANJE.json`
*   **Znanje:** `99_ZNANJE/`

**Pravilo:** Ako obrišeš folder, obrisao si dio mozga tvrtke.
