# STRATEŠKI PLAN RAZVOJA SUSTAVA V.A.L.T.E.R.
**Dokument:** Operativni Plan (Zadaci)
**Status:** Aktivno (Faza 1 - Infrastruktura)
**Prioritet:** Apsolutni
**Izvorni Dokument:** VIZIJA-I-STRATEGIJA.md

---

## 🏗️ FAZA 1: TRANSPLANTACIJA TEHNOLOŠKE OSNOVE
*Cilj: Osigurati da Valter ima "osjetila" i "udove" (dctx i tools) preuzete iz projekta Eris-Code, ali prilagođene za rad unutar TFS (TEJL File System).*

- [ ] **1.1. Integracija Modula za Vid (`internal/dctx`):**
    - [ ] Kopirati kompletnu strukturu `internal/dctx` iz projekta `eris-code`.
    - [ ] Osigurati da `state.gob` pamti stanja datoteka unutar `00_SUSTAV/CACHE` kako ne bismo trošili tokene na nepromijenjene sektore (npr. arhivu računa).
    - [ ] **Napomena:** Zadržati engleske nazive varijabli unutar `dctx` paketa radi lakšeg održavanja.

- [ ] **1.2. Implementacija Izvršnih Alata (Ruke):**
    - [ ] Implementirati `write_file` i `run_shell_command` u `internal/tools`.
    - [ ] Ovi alati su nužni da bi Valter mogao samostalno pisati izvještaje u `01_UPRAVA` ili kreirati naloge u `02_FINANCIJE`.

- [ ] **1.3. Kognitivna Matrica (Brain Logic):**
    - [ ] Implementirati robustan "Three-Prong" sustav odlučivanja (Info / Interactive / Execution) inspiriran Erisom, ali ga prilagoditi strukturi "Sektora".
    - [ ] AI mora znati razlikovati upit "Koliko imamo novaca?" (samo čitanje) od "Kreiraj nalog za plaćanje" (akcija).

---

## 🧠 FAZA 2: USPOSTAVA SEKTORA I AGENATA
*Cilj: Implementirati logiku iz dokumenta VIZIJA-I-STRATEGIJA. Valter više nije jedna osoba, on je orkestrator agenata.*

- [ ] **2.1. Sektor FINANCIJE (Agent: Drugarica Milka):**
    - [ ] Kreirati `internal/agents/accountant.go`.
    - [ ] Implementirati tvrdu logiku (Go funkcije, ne AI halucinacije) za izračun hrvatskih plaća (Bruto/Neto/Doprinosi).
    - [ ] Omogućiti Milki da čita `.pdf` ili `.txt` iz `02_FINANCIJE/ULAZNI_RACUNI`.

- [ ] **2.2. Sektor UPRAVA (Agent: Drug Branimir):**
    - [ ] Kreirati `internal/agents/evaluator.go`.
    - [ ] Branimir mora znati čitati sažetke drugih agenata i donositi odluke koje se zapisuju u `01_UPRAVA/ODLUKE`.

- [ ] **2.3. Sektor KOMUNIKACIJA (Agent: Referent):**
    - [ ] Kreirati logiku za čitanje `INBOX` foldera i pisanje draftova u `OUTBOX`.
    - [ ] Implementirati praćenje `KLIJENTI.yaml` (primitivni CRM na datotečnom sustavu).

---

## ⏰ FAZA 3: BIORITAM I AUTONOMIJA
*Cilj: Pretvaranje Valtera iz "CLI alata" u "Sistemski Servis" (Daemon).*

- [ ] **3.1. Scheduler (Vremenska Osa):**
    - [ ] Implementirati `valter daemon` mod rada.
    - [ ] Sustav se mora "buditi" u zadanim intervalima (npr. 08:00 Jutarnji brifing, 16:00 Popodnevni wrap-up).
    - [ ] Valter mora biti svjestan vremena (npr. "Danas je 15. u mjesecu, rok za PDV je za 5 dana").

- [ ] **3.2. Interna Komunikacija (Queue):**
    - [ ] Agenti komuniciraju asinkrono putem datoteka u `98_PROTOKOL/INTERNI_NALOZI`.
    - [ ] Npr. Branimir ostavi nalog Milki. Milka se probudi, odradi, i ostavi izvještaj.

---

## 🛡️ FAZA 4: SIGURNOST I PROTOKOL (Likvidatura)
*Cilj: Human-in-the-Loop mehanizmi.*

- [ ] **4.1. Protokol Odobrenja:**
    - [ ] Svaka destruktivna akcija ili financijska transakcija rezultira `.pending` datotekom u `98_PROTOKOL/ZA_ODOBRENJE`.
    - [ ] Akcija se izvršava tek kad čovjek preimenuje datoteku u `.approved` (ili kad Valter detektira taj "digitalni potpis").

---

**NAPOMENA:**
Trenutno smo na početku **FAZE 1**. Fokus je isključivo na transplantaciji `dctx` paketa iz Eris-Code repozitorija kako bismo Valteru dali "vid". Bez vida, ne može upravljati sektorima.
