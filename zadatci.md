# STRATEŠKI PLAN RAZVOJA SUSTAVA V.A.L.T.E.R.
**Dokument:** Operativni Plan (Zadaci)
**Status:** Aktivno (Prijelaz u Fazu 2)
**Prioritet:** Sektor Financije

---

## ✅ FAZA 1: TRANSPLANTACIJA TEHNOLOŠKE OSNOVE (GOTOVO)
*Status: Uspješno implementirano.*

- [x] **1.1. Integracija Modula za Vid (`internal/dctx`):**
    - [x] Implementiran `dctx` paket s pamćenjem stanja (`state.gob`) u `00_SUSTAV/CACHE`.
    - [x] Povezan s `tools.RunDctxAndGetContext`.

- [x] **1.2. Implementacija Izvršnih Alata (Ruke):**
    - [x] Implementiran `write_file`.
    - [x] Implementiran `run_shell_command`.

- [x] **1.3. Kognitivna Matrica (Brain Logic):**
    - [x] Implementirana `ReAct` petlju u `Brain`.
    - [x] Implementiran `RunMeeting` (Sub-Agent za složene zadatke).
    - [x] Alati registrirani u `registry.go`.

---

## 🧠 FAZA 2: USPOSTAVA SEKTORA I AGENATA (U TIJEKU)
*Cilj: Implementirati domensku logiku. Valter mora postati stručnjak, a ne samo generalist.*

- [ ] **2.1. Sektor FINANCIJE (Agent: Drugarica Milka):**
    - [ ] Kreirati paket `internal/finance` s hard-kodiranim poreznim stopama za RH (2025).
    - [ ] Implementirati alat `calculate_salary_hr` koji prima Bruto iznos i vraća detaljan izračun.
    - [ ] Kreirati `internal/agents/accountant.go` (Persona: Stroga, precizna).
    - [ ] Omogućiti Milki da kreira `ISPLATNA_LISTA.txt` na temelju izračuna.

- [ ] **2.2. Sektor UPRAVA (Agent: Drug Branimir):**
    - [ ] Kreirati `internal/agents/evaluator.go`.
    - [ ] Branimir mora znati delegirati zadatke Milki (ostavljanjem naloga u `98_PROTOKOL`).

- [ ] **2.3. Sektor KOMUNIKACIJA (Agent: Referent):**
    - [ ] Implementirati praćenje `KLIJENTI.yaml`.

---

## ⏰ FAZA 3: BIORITAM I AUTONOMIJA
*Cilj: Pretvaranje Valtera iz "CLI alata" u "Sistemski Servis" (Daemon).*

- [ ] **3.1. Scheduler (Vremenska Osa):**
    - [ ] Implementirati `valter daemon` mod rada.
    - [ ] Budilica i Cron poslovi.

- [ ] **3.2. Interna Komunikacija (Queue):**
    - [ ] Asinkrona komunikacija među agentima putem datoteka.

---

## 🛡️ FAZA 4: SIGURNOST I PROTOKOL (Likvidatura)
- [ ] **4.1. Protokol Odobrenja:**
    - [ ] Implementirati `.pending` -> `.approved` mehanizam.

---
