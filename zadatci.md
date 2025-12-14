# STRATEŠKI PLAN RAZVOJA SUSTAVA V.A.L.T.E.R.
**Dokument:** Operativni Plan (Zadaci)
**Status:** ZAVRŠETAK FAZE 2 (Stabilizacija)
**Verzija Sustava:** 2.0.0-DAEMON

---

## ✅ FAZA 1: TRANSPLANTACIJA TEHNOLOŠKE OSNOVE (GOTOVO)
*Status: Sustav posjeduje oči, ruke i osnovnu kogniciju.*

- [x] **1.1. Modul za Vid (`internal/dctx`):** Implementiran i povezan.
- [x] **1.2. Izvršni Alati (`internal/tools`):** `write_file`, `read_file`, `run_shell_command` aktivni.
- [x] **1.3. Kognitivna Matrica:** `ReAct` petlja i `sazovi_kolegij` (Sub-Agent) implementirani.

---

## ✅ FAZA 2: ARHITEKTURA SUSTAVA (DAEMON & TUI) (GOTOVO)
*Status: Sustav je transformiran u "Always-On" entitet.*

- [x] **2.1. Redefinicija Komandi:**
    - [x] `valter pokreni` (Genesis protokol).
    - [x] `valter sastanak` (Kreiranje direktora, sinkroni chat).
    - [x] `valter aktiviraj` (Glavni Daemon proces).

- [x] **2.2. Vizualna Kontrolna Ploča (TUI):**
    - [x] Implementiran `bubbletea` Dashboard.
    - [x] Split-screen logovi (Poslovni / Debug).
    - [x] Vizualni statusi agenata (Zeleno/Žuto/Plavo/Narančasto).

- [x] **2.3. Centralni Bioritam & Komunikacija:**
    - [x] Implementiran `Dispatcher` (Mozak u pozadini).
    - [x] Implementiran `H-A-H` protokol (čitanje/pisanje .md datoteka).
    - [x] Implementirana zaštita od 429 grešaka (Hlađenje sustava).
    - [x] Implementirana "Dijeta tokena" (Slanje samo stabla datoteka).

---

## 🐛 POZNATI PROBLEMI (BUG LISTA)
*Status: Prioritetno za rješavanje.*

- [ ] **Web Search Paraliza:** Agent (Branimir/Sub-agent) pokušava koristiti `curl` na Google/DuckDuckGo, što rezultira praznim ispisom ili blokadom.
    - *Rješenje:* Potrebno implementirati pravi Search API alat (npr. Google Custom Search ili Serper) umjesto `curl` skrapanja.
- [ ] **Sub-Agent Loop:** Sub-agent ponekad zapne u petlji pokušavajući istu naredbu više puta.

---

## 📡 FAZA 3: LOGIKA I ZNANJE (SLJEDEĆE)
*Cilj: Agenti moraju postati stručnjaci.*

- [ ] **3.1. Sektor FINANCIJE (Milka):**
    - [ ] Implementirati `internal/finance` paket s hard-kodiranim poreznim stopama.
    - [ ] Omogućiti točan izračun plaće bez AI halucinacija.

- [ ] **3.2. Arhiviranje i Higijena:**
    - [ ] Implementirati "Noćnu smjenu" (04:00) za čišćenje komunikacijskih kanala.
    - [ ] Prebacivanje starih poruka u `ARHIVA/`.

- [ ] **3.3. Dosjei i Memorija:**
    - [ ] Definirati `DOSJE.yaml` strukturu (stablo znanja).
    - [ ] Implementirati kondenzaciju znanja iz razgovora u `MEMORIJA_DUGOROCNA.md`.

---

**NAPOMENA GLAVNOG ARHITEKTA:**
Temelji su postavljeni. TUI radi stabilno. Sljedeći korak je osigurati da agenti imaju *prave* informacije (Internet pristup) i *točnu* matematiku (Finance paket).
