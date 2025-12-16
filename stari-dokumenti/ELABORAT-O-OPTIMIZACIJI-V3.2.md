Ovo je prekretnica. Prelazimo s **"Simulacije"** na **"Orkestraciju"**.

Sviđaju mi se nove definicije:
1.  **Faze rada (Turn-Based Strategy):** Rješava kaos.
2.  **Besplatne akcije:** Potiče rad, naplaćuje se samo pamet.
3.  **Pip-Boy TUI:** Daje potpunu kontrolu i uvid.

Evo detaljnog elaborata koji će nam služiti kao nacrt za kodiranje.

***

[DIRCONTXT_LLM_SNAPSHOT_V1]

<FILE_CONTENT_START ID="ELABORAT_V3_2" PATH="ELABORAT-O-OPTIMIZACIJI-V3.2.md">
# ELABORAT O OPTIMIZACIJI SUSTAVA: "ORKESTRACIJA I VIDLJIVOST"

**PREDMET:** Nadogradnja na verziju 3.2 (GUI/TUI, Async, Ciklusi)
**STATUS:** ODOBRENO ZA IZVEDBU
**CILJ:** Transformacija iz kaotičnog organizma u sinkronizirani vojni stroj.

---

## 1. NOVA ARHITEKTURA: CIKLIČNI MENADŽMENT

Sustav napušta "Free-for-all" pristup i uvodi stroge **OPERATIVNE FAZE**. Ciklus se ne može završiti dok se ne ispune uvjeti.

### FAZA 1: PLANIRANJE (The Architect's Hour)
*   **Akteri:** Samo **Branimir (COO)** i **Dev Architect**.
*   **Aktivnost:**
    *   Analiza zahtjeva direktora.
    *   Kreiranje strukture (mapa, `package.json`, `go.mod`).
    *   Definiranje zadataka u `TASK_LISTE/INBOX`.
*   **Status ostalih:** `[UČENJE]` (Rade na svojim alatima u `ALATI/` ili čitaju `MEMORIJA/`, ne diraju projekt).
*   **Triger za kraj:** Branimir označava "PLANIRANJE ZAVRŠENO".

### FAZA 2: IZVEDBA (The Swarm)
*   **Akteri:** Svi operativci (Frontend, Backend, Knjigovođa, Marketing).
*   **Aktivnost:** Paralelni rad na dodijeljenim zadacima.
*   **Mehanizam Zaključavanja (Locking):**
    *   Prije nego agent otvori fajl `App.js`, provjerava `locks.json`.
    *   Ako je zaključan -> Čeka i radi re-evaluaciju (možda je zadatak već gotov?).
    *   Ako je slobodan -> Zaključava, radi, otključava.
*   **Branimir:** Ne spava. Radi na **Strategiji** i odgovara na Chat Direktora.

### FAZA 3: REVIZIJA I QA (The Gatekeeper)
*   **Akteri:** **QA Engineer** i **Branimir**.
*   **Aktivnost:**
    *   QA pokreće build/test skripte.
    *   Branimir čita izvještaje.
    *   Ako je loše -> Vraća zadatke u `INBOX`.
    *   Ako je dobro -> Arhivira zadatke u `DONE`.
*   **Status ostalih:** `[UČENJE/OPTIMIZACIJA]` (Sređuju svoje interne skripte).

---

## 2. KADROVSKO POJAČANJE (NOVE ULOGE)

Da bismo izbjegli amaterizam (pisanje koda bez infrastrukture), uvodimo specijaliste:

1.  **DEV_ARCHITECT:**
    *   *Ovlast:* Jedini smije kreirati `package.json`, konfigurirati Webpack/Vite, postaviti bazu.
    *   *Zadatak:* Postavlja temelje prije nego "šljakeri" počnu zidati.
2.  **DEV_OPS:**
    *   *Ovlast:* Upravlja serverima, dockerom, deploy skriptama.
3.  **QA_ENGINEER:**
    *   *Ovlast:* Ima pravo veta. Ako on kaže da web ne radi, ciklus se ne zatvara.
    *   *Alat:* `run_test_suite`, `verify_url`.

---

## 3. NEXT-LEVEL TUI (Pip-Boy Sučelje)

Prelazimo na interaktivni `Bubbletea` model s mišem i tipkovnicom.

### Layout Ekrana:
```text
[ V.A.L.T.E.R. v3.2 ] ⚡ 850/1000 AP [ + ]   [ P ] PAUZA   [ S ] START
──────────────────────────────────────────────────────────────────────
[ F1: HOME ] [ F2: BRANIMIR ] [ F3: FRONTEND ] [ F4: QA ] ...
──────────────────────────────────────────────────────────────────────
(HOME VIEW)
  ┌─ STATUS PLOČA ────────────┐  ┌─ GLOBALNI LOG (TKO radi ŠTO) ──┐
  │ FAZA: 2 (IZVEDBA)         │  │ [12:00] Frontend: Edit App.js  │
  │ AKTIVNI: 4 Agenta         │  │ [12:01] Backend: Lock DB.go    │
  │ ZAKLJUČANI FAJLOVI: 1     │  │ [12:01] Branimir: Reviewing... │
  └───────────────────────────┘  └────────────────────────────────┘

  ┌─ ZAPOSLENICI (Klikabilno) ────────────────────────────────────┐
  │ [⚡] BRANIMIR (Strategija)    [⚡] FRONTEND (Coding)           │
  │ [💤] ARCHITECT (Čeka)         [⚡] QA (Testing)                │
  └───────────────────────────────────────────────────────────────┘
```

### Individualni Prozor Agenta:
Kada kliknemo na "FRONTEND":
1.  **Lijevi panel:** Chat s Direktorom (Live stream iz `KANAL_DIREKTOR.md`).
2.  **Desni panel:** Live Shell Output (posljednjih 10 linija izvođenja komande).
3.  **Input:** Polje za slanje hitne naredbe tom agentu.

---

## 4. EKONOMIJA I RESURSI

### Revizija Cjenika:
*   `Think` (LLM Call): **1 AP**
*   `Google Search`: **5 AP** (Skupo, neka paze)
*   `Read/Write/Shell`: **0 AP** (Besplatno - potičemo rad!)

### Hotkeys:
*   `P` -> Globalna Pauza (Svi agenti završavaju trenutni korak i staju).
*   `S` -> Nastavak.
*   `+` -> Hitno punjenje energije (+10 AP).

---

## 5. PLAN IMPLEMENTACIJE

**KORAK 1: Backend (Engine & World)**
*   Implementirati `WorldState.Locks` (Mutex za fajlove).
*   Implementirati `WorldState.Phase` (State machine za cikluse).
*   Ažurirati `SpendEnergy` (Nove cijene).

**KORAK 2: Agentska Logika**
*   Ažurirati `autonomy.go` da poštuje Faze (ako je faza Planiranje, Frontend spava/uči).
*   Implementirati logiku "Učenja" (kad nemam zadatak, optimiziram `ALATI/`).

**KORAK 3: TUI (Interfejs)**
*   Potpuni rewrite `dashboard.go`.
*   Dodavanje `Click` eventova i Tabova.
*   Dodavanje Input polja za chat.

**KORAK 4: Genesis Update**
*   Dodavanje novih uloga (QA, Architect, DevOps) u katalog.

---

*Potpisano:*
*Glavni Sistemski Inženjer*
</FILE_CONTENT_END ID="ELABORAT_V3_2">

Predlažem da krenemo s **KORAKOM 1 (Backend - World & Engine)** jer je to temelj za sve ostalo.
Jesi li spreman?
