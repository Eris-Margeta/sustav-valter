# STRATEŠKI PLAN RAZVOJA SUSTAVA V.A.L.T.E.R.
**Dokument:** Operativni Plan (Zadaci)
**Status:** Aktivno (Prijelaz u Fazu 2 - Transformacija)
**Izvorni Dokument:** ELABORAT-NADOGRADNJA.md (Verzija 4.0)

---

## ✅ FAZA 1: TRANSPLANTACIJA TEHNOLOŠKE OSNOVE (GOTOVO)
*Status: Sustav posjeduje oči, ruke i osnovnu kogniciju.*

- [x] **1.1. Modul za Vid (`internal/dctx`):** Implementiran i povezan.
- [x] **1.2. Izvršni Alati (`internal/tools`):** `write_file` i `run_shell_command` aktivni.
- [x] **1.3. Kognitivna Matrica:** `ReAct` petlja i `sazovi_kolegij` (Sub-Agent) implementirani.

---

## 🏗️ FAZA 2: ARHITEKTURA SUSTAVA (DAEMON & TUI)
*Cilj: Transformacija iz "One-Off" alata u "Always-On" entitet.*

- [ ] **2.1. Redefinicija Komandi (`cmd/valter/main.go`):**
    - [ ] **`valter pokreni`** (bivši `init`): Implementirati upozorenje prije prepisivanja konfiguracije.
    - [ ] **`valter sastanak`** (bivši `consult`): Implementirati sinkroni chat s Branimirom za strateške odluke.
    - [ ] **`valter status`**: Implementirati detaljni ispis (Uptime, stanje svakog agenta).
    - [ ] **`valter aktiviraj`**: Glavna komanda koja pokreće Daemon proces.

- [ ] **2.2. Vizualna Kontrolna Ploča (Dashboard):**
    - [ ] Implementirati TUI koristeći `bubbletea` biblioteku.
    - [ ] **Dizajn:** Grid prikaz agenata (kućice).
    - [ ] **Logika boja:**
        - 🟩 Zeleno (Mirovanje)
        - 🟨 Žuto (Komunikacija)
        - 🟦 Plavo (Rad)
        - 🟥 Crveno (Greška)
    - [ ] **Log Panel:** Prikaz zadnjih sistemskih logova.

- [ ] **2.3. Centralni Bioritam (The Loop):**
    - [ ] Implementirati `Ticker` u Daemonu (otkucaji srca sustava).
    - [ ] Implementirati `Request Queue` (Red čekanja) za AI zahtjeve (poštivanje RPM limita).

---

## 📡 FAZA 3: KOMUNIKACIJSKI PROTOKOL (H-A-H)
*Cilj: Implementacija asinkrone komunikacije putem datoteka.*

- [ ] **3.1. Infrastruktura Kanala:**
    - [ ] Ažurirati `Genesis` da kreira `05_LJUDI` i `00_SUSTAV/AGENTI`.
    - [ ] Implementirati formatiranje poruka (Zaglavlje, Sadržaj, Odgovor).

- [ ] **3.2. Logika Detekcije (Reader):**
    - [ ] Implementirati parser koji prepoznaje odgovor **samo ako** iza `ERIS:` slijede >2 znaka (non-whitespace).
    - [ ] Implementirati "Pravilo šutnje" (nema spama ako nema odgovora).

- [ ] **3.3. Arhiviranje i Održavanje:**
    - [ ] Implementirati "Noćnu smjenu" (04:00).
    - [ ] Logika za prebacivanje u `ARHIVA/MJESEC_GODINA.md`.
    - [ ] Logika za dodavanje arhive u `.valterignore`.

---

## 🧠 FAZA 4: AUTONOMIJA I KADROVSKA
*Cilj: Sustav koji sam raste i uči.*

- [ ] **4.1. Protokol Zapošljavanja:**
    - [ ] Implementirati naredbu "Zaposli X" (preko Sastanka).
    - [ ] Implementirati **Vremensku odgodu**:
        - Ljudi: 6 sati (unos podataka).
        - Agenti: 12 sati (6h setup + 6h edukacija).

- [ ] **4.2. Dosjei i Memorija:**
    - [ ] Definirati `DOSJE.yaml` strukturu (stablo znanja).
    - [ ] Implementirati kondenzaciju znanja iz razgovora u `MEMORIJA_DUGOROCNA.md`.

- [ ] **4.3. Samostalno Učenje:**
    - [ ] Omogućiti agentima da pišu vlastite skripte u `ALATI` folder.

---

**NAPOMENA GLAVNOG ARHITEKTA:**
Trenutni prioritet je **FAZA 2**. Bez Daemona i TUI-ja nemamo "tijelo" u kojem će živjeti komunikacijski protokol.
