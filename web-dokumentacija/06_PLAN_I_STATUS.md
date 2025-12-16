# DNEVNIK RADOVA I PLAN RAZVOJA

**OBJEKT:** Repozitorij Izvornog Koda
**ODGOVORNA OSOBA:** Glavni Arhitekt
**STATUS PROJEKTA:** OPERATIVAN (FAZA 5: ORKESTRACIJA I KOMANDA)
**VERZIJA SUSTAVA:** 4.0.0 (Command Center Update)

---

## 🏗️ TRENUTNI STATUS

Sustav je evoluirao iz "autonomne simulacije" u **"Orkestrirani Pogon"**.
Više nemamo kaos gdje svi rade sve. Uveli smo stroge **Faze (Phasing)** i **Zaključavanje resursa (Resource Locking)**.

Također, korisničko sučelje (TUI) je potpuno redizajnirano. Više nije samo pasivni ekran ("Akvarij"), već interaktivni **Komandni Most** s tabovima i direktnom kontrolom agenata.

### ✅ ZAVRŠENO (DONE)

#### Backend (Jezgra v3.2)
*   [x] **File Locking Mehanizam:** Agenti moraju pozvati `lock_file` prije pisanja. Ako je zauzeto, čekaju.
*   [x] **Faze Projekta:** Sustav prepoznaje faze `PLANIRANJE`, `IZVEDBA` i `REVIZIJA`.
*   [x] **Uvjetna Autonomija:** Agenti spavaju ako nije njihova faza (npr. Frontend Dev ne radi dok je faza Planiranje).
*   [x] **Nove Uloge:** U katalog dodani `DEV_ARCHITECT`, `QA_ENGINEER` i `DEV_OPS`.

#### Frontend (TUI v4.0)
*   [x] **Tabbed Interface:** Implementirana navigacija (`F1: Nadzor`, `F2: Komunikacija`, `F3: Izvješća`).
*   [x] **Interaktivni Chat:** Slanje naredbi agentima izravno iz terminala (bez ručnog uređivanja fajlova).
*   [x] **Visual Feedback:** Prikaz zaključanih datoteka i trenutne faze u zaglavlju.
*   [x] **Intel Viewer:** Preglednik generiranih izvještaja unutar aplikacije.

---

## 🔥 AKTIVNI RADNI NALOZI (TODO)

Sustav je tehnički spreman, sada ga treba "naučiti" poslu kroz praksu.

*   [ ] **Tranzicijska Logika:** Trenutno prijelaz iz `PLANIRANJA` u `IZVEDBU` okida automatski, ali prijelaz u `REVIZIJU` još uvijek zahtijeva ljudsku (ili Branimirovu) intervenciju. Potrebno je definirati kriterije za "Kraj Izvedbe".
*   [ ] **Dugoročna Memorija:** Agenti i dalje zaboravljaju naučene lekcije nakon restarta (osim ako ih ne zapišu u fajl). Implementirati `knowledge_base.json`.
*   [ ] **Sleep Mode:** Implementirati stvarnu hibernaciju procesa tijekom noći radi uštede API troškova.

---

## 📅 POVIJEST PROMJENA (CHANGELOG)

### [4.0.0] - 16.12.2025. - "COMMAND CENTER"
*   **Redizajn TUI-a:** Prijelaz na `bubbletea/bubbles` komponente.
*   **Interaktivnost:** Dodana podrška za tipkovnicu (Input polja, Enter za slanje).
*   **Bugfix:** Riješen problem s duplim agentima ("Branimir" vs "BRANIMIR") i nepronalaskom kanala.

### [3.2.0] - 16.12.2025. - "ORKESTRACIJA"
*   **Engine Update:** Uveden `WorldState.Phase` i `WorldState.Locks`.
*   **Novi Alati:** `lock_file`, `unlock_file`.
*   **Agent Logic:** Agenti provjeravaju fazu prije buđenja.
*   **Kernel:** `Brain.Think` sada prima ID agenta za potrebe autorizacije nad datotekama.

### [3.1.0] - 16.12.2025. - "DISCIPLINA I STRUKTURA"
*   **Popravak Curenja Energije:** Naplata energije sada se vrši za svaki korak razmišljanja (`Think`), a ne samo za ulazak u funkciju.
*   **Task Routing:** Agenti sada analiziraju sadržaj datoteke zadatka prije preuzimanja. Ako piše "ZADATAK ZA [DRUGOG]", ignoriraju ga.
*   **Prompt Engineering:** Rukovoditelj (Branimir) je dobio stroge upute da mora *kreirati* datoteke zadataka, a ne samo pričati o njima.
*   **Novi Alat:** Implementiran `move_file` za bolju higijenu datotečnog sustava.

### [3.0.0] - 16.12.2025. - "LIVING ENGINE" (GENESIS REDUX)
*   **Nova Arhitektura:** Potpuni rewrite kernela. Izbačen `dispatcher`, uveden `engine/loop`.
*   **Energetski Sustav:** Implementiran globalni `WorldState` s limitom od 1000 AP dnevno.
*   **Autonomija:** Agenti više ne čekaju ping od korisnika. Sami provjeravaju `TASK_LISTE` i `INBOX`.
*   **Anti-Laziness:** Ako agent nema posla, javlja se šefu za instrukcije.

### [2.1.0] - 14.12.2025. - "DOBA INTELIGENCIJE"
*   Web Search integracija.
*   Hiring Modul (Zapošljavanje).
*   Checkpointing stanja mozga.

### [2.0.0-DAEMON] - 14.12.2025.
*   Prijelaz na "Always-On" Daemon.
*   H-A-H Protokol.

---

## 🔮 VIZIJA 2026

Sustav se kreće prema točki gdje će ljudski direktor biti potreban samo za **fizičke potpise** i **financijske transakcije**. Sve ostalo (strategija, izvedba, koordinacija) bit će u rukama V.A.L.T.E.R.-a.

---

**NAPOMENA ARHIVARA:**
*Sustav troši resurse (API cost) dok je živ. Preporučuje se gašenje (`CTRL+C`) tijekom noći dok ne implementiramo automatski "Sleep Mode" vezan uz stvarno vrijeme.*
