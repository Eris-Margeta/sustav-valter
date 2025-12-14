# UPUTE ZA RAZVOJ I ODRŽAVANJE (DEV GUIDE)

**CILJNA SKUPINA:** Inženjeri održavanja i AI Agenti
**KLASA:** 005-02/25-DEV
**VERZIJA:** 2.1.0

---

## I. PROTOKOL ČITANJA KONTEKSTA (DCTX)

Sustav koristi specijalizirani alat `dctx` (Directory Context) za "gledanje" datoteka.
Ovo je **KRITIČNO** za ispravan rad AI modela.

### 🛑 PROBLEM (Halucinacija Formata)
AI modeli često brkaju **Ulazni Format** (kako im mi šaljemo podatke) s **Izlaznim Formatom** (kako oni trebaju pisati kod).

### ✅ RJEŠENJE (Pravila za AI)
Kada AI piše kod, **NE SMIJE** koristiti `dctx` tagove (`<FILE_CONTENT>`).
Mora vratiti samo čisti kod ili koristiti alat `write_file`.

**Ispravan format odgovora AI-a:**
> **File:** `internal/monitor/monitor.go`
> ```go
> package monitor
> ... (cijeli kod) ...
> ```

---

## II. ALATI I MOGUĆNOSTI (TOOLING)

Agenti nisu samo tekstualni procesori. Oni imaju **RUKE i OČI**.

### 1. Web Search (Oči)
Koristimo **Google Custom Search JSON API** s lokalnim cache-om.
*   **Alat:** `google_search(query)`
*   **Cache:** Rezultati se pamte 7 dana u `00_SUSTAV/CACHE/search_history.json`.
*   **Konfiguracija:** Zahtijeva `VALTER_SEARCH_KEY` i `VALTER_SEARCH_CX` u varijablama okoline.

### 2. Shell Executor (Ruke)
Agenti imaju mogućnost izvršavanja bash naredbi (`run_shell_command`).
*   **Svrha:** Samostalno kreiranje alata (npr. `kalkulator_place.py`).
*   **Ograničenje:** Agent smije operirati **isključivo** unutar svog radnog direktorija.

### 3. Hiring (HR)
*   **Alat:** `hire_agent(role_id)`
*   **Restrikcija:** Ovaj alat smije koristiti **samo** Agent Branimir (Uprava) i to **isključivo** uz eksplicitno odobrenje Direktora.

---

## III. SIGURNOSNI PROTOKOL (PYTHON & NODE)

Budući da agenti sami pišu kod, moramo osigurati da ne unište host sustav.

### 🐍 PYTHON (v3.12+)
1.  **ZABRANA GLOBALNIH INSTALACIJA:**
    *   Strogo je zabranjeno koristiti `pip install` u rootu sustava.
    *   Zabranjeno je mijenjati sistemski Python.
2.  **VIRTUALNA OKRUŽENJA (VENV):**
    *   Svaki agent ili projekt mora imati svoj `.venv`.
    *   **Kreiranje:** `python3 -m venv .venv`
    *   **Instalacija:** `./.venv/bin/pip install pandas`
    *   **Izvršavanje:** `./.venv/bin/python skripta.py`

### 🟢 NODE.JS / GO
*   Sve ovisnosti moraju biti lokalne (`node_modules`, `vendor`).
*   Nema `npm install -g`.

---

## IV. PRAVILA KODIRANJA (GOLANG JEZGRA)

1.  **Jezik:** Go 1.25+
2.  **Arhitektura:** Modularni monolit.
    *   `/internal/kernel` - Mozak, Limiter, Checkpointing.
    *   `/internal/genesis` - Logika zapošljavanja i kreiranja mapa.
    *   `/internal/tools` - Implementacija alata (Search, Shell, File).
3.  **Error Handling:**
    *   Greške su "Zastoji u proizvodnji". Moraju biti deskriptivne.
    *   Koristiti `fmt.Errorf("kontekst: %w", err)`.

---

## V. PERZISTENCIJA (FILESYSTEM DB)

Sve je na disku. Nemamo SQL bazu.
*   **Konfiguracija:** `00_SUSTAV/CONFIG.yaml`
*   **Memorija:** `brain_state.json` (Checkpointing kognitivne petlje).
*   **Logovi:** `00_SUSTAV/LOGOVI/` (Real-time zapis).
*   **Znanje Agenta:** `00_SUSTAV/AGENTI/[IME]/MEMORIJA/`.

**Pravilo:** Ako obrišeš folder, obrisao si dio mozga tvrtke. Backupirajte mapu `00_SUSTAV`.
