# DNEVNIK RADOVA I PLAN RAZVOJA

**OBJEKT:** Repozitorij Izvornog Koda
**ODGOVORNA OSOBA:** Glavni Arhitekt
**STATUS PROJEKTA:** OPERATIVAN (FAZA 5.5: STABILIZACIJA)
**VERZIJA SUSTAVA:** 4.5.5 (Stabilization & Humanization Update)

---

## 🏗️ TRENUTNI STATUS

Sustav je uspješno nadograđen na verziju 4.5.5. Nakon inicijalne implementacije "Organskog Kolektiva", proveli smo seriju ključnih popravaka i poboljšanja koji su sustav učinili značajno inteligentnijim, stabilnijim i ugodnijim za korištenje.

Rukovoditelj (COO) sada ispravno prima i izvršava inicijalne naredbe, proaktivno zapošljava i delegira zadatke. Agenti su "humanizirani" – koriste svoja imena i svjesni su svoje uloge u hijerarhiji. Komandni Most (TUI) je potpuno funkcionalan, s ispravljenim kontrolama, višelinijskim unosom poruka i potpuno operativnim tabovima za Izvješća i Arhivu.

Sustav je sada u stanju visoke operativne spremnosti.

### ✅ ZAVRŠENO (DONE)

#### Backend (Jezgra v4.5.5)
*   [x] **Organski Kolektiv:** Implementirana puna hijerarhijska struktura sa 16 jedinstvenih agenata.
*   [x] **Psihološki Profili:** Svaki agent posjeduje `PSIHA.yaml` datoteku koja definira njegovu osobnost i stanje.
*   [x] **Humanizacija:** Agenti sada imaju puna imena (`FullName`) koja koriste u komunikaciji.
*   [x] **Inteligentno Zapošljavanje:** Rukovoditelj može zaposliti agente koristeći općenite pojmove, a sustav pronalazi najbolju ulogu.
*   [x] **Filozofija Delegiranja:** Rukovoditelj je programiran da primarno delegira zadatke.
*   [x] **Ispravak Inicijalne Poruke:** Inicijalna naredba Direktora se sada ispravno usmjerava u komunikacijski kanal Rukovoditelja (COO).
*   [x] **File Locking Mehanizam:** Agenti moraju pozvati `lock_file` prije pisanja.
*   [x] **Faze Projekta:** Sustav prepoznaje faze `PLANIRANJE`, `IZVEDBA` i `REVIZIJA`.

#### Frontend (TUI v4.5.5)
*   [x] **Potpuna Funkcionalnost Tipki:** `Ctrl+C` i `F1-F5` tipke sada rade ispravno.
*   [x] **Višelinijski Unos Poruka:** Komunikacijski prozor (F2) sada podržava višelinijski unos i `paste`.
*   [x] **Funkcionalna Arhiva (F4):** Tab za arhivu omogućuje pregledavanje i otvaranje datoteka.
*   [x] **Pametna Izvješća (F3):** Tab za izvješća automatski pronalazi sve relevantne dokumente.
*   [x] **Prikaz Imena (F5):** Tab za zaposlenike ispravno prikazuje puna imena agenata.

---

## 🔥 AKTIVNI RADNI NALOZI (TODO)

*   [ ] **Tranzicijska Logika Faza:** Automatizirati prijelaz iz `IZVEDBE` u `REVIZIJU` i natrag u `PLANIRANJE`.
*   [ ] **Dugoročna Memorija:** Implementirati vektorsku bazu podataka (npr. `knowledge_base.db`) za trajno pamćenje.
*   [ ] **Napredne TUI Funkcije:** Dodati mogućnost pretraživanja unutar Arhive (F4) i interaktivno slanje signala agentima.
*   [ ] **Dinamičko Kreiranje Uloga:** Potpuno implementirati logiku gdje Rukovoditelj može kreirati potpuno nove uloge uz pomoć LLM-a.
*   [ ] **Sleep Mode:** Implementirati stvarnu hibernaciju procesa tijekom noći radi uštede API troškova.

---

## 📅 POVIJEST PROMJENA (CHANGELOG)

### [4.5.5] - 17.12.2025. - "STABILIZACIJA I HUMANIZACIJA"
*   **KRITIČNI POPRAVAK (TUI):** Restrukturirana `Update` petlja kako bi `Ctrl+C` i `F-tipke` uvijek bile funkcionalne, rješavajući problem "crnog ekrana" i zaključanog sučelja.
*   **Poboljšanje (TUI):** Standardni `textinput` zamijenjen s `textarea` za punu podršku višelinijskog unosa.
*   **Poboljšanje (TUI):** Unaprijeđena logika za F3 (Izvješća) i F4 (Arhiva) tabove.
*   **Poboljšanje (Agenti):** Agenti sada koriste svoja puna imena u komunikaciji i prikazu, preuzeta iz `DOSJE.yaml`.
*   **POPRAVAK (Jezgra):** Inicijalna poruka Direktora se sada ispravno usmjerava u kanal Rukovoditelja (COO), osiguravajući da on primi prvu naredbu.

### [4.5.0] - 17.12.2025. - "ORGANSKI KOLEKTIV"
*   **Nadogradnja (Jezgra):** Implementirana puna hijerarhijska struktura od 16 agenata s razinama (Uprava, Menadžment, Operativa).
*   **Nadogradnja (Agenti):** Uvedeni psihološki profili (`PSIHA.yaml`) koji utječu na ponašanje agenata.
*   **Novi Alati:** Dodani `delegate_task` i `update_psychology`.
*   **Poboljšanje (Agenti):** Rukovoditelj (COO) je "osviješten" o svim dostupnim ulogama i programiran da primarno delegira.
*   **Poboljšanje (Zapošljavanje):** Uvedeno inteligentno prepoznavanje ("fuzzy search") za `hire_agent` naredbu.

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
*   **Popravak Curenja Energije:** Naplata energije sada se vrši za svaki korak razmišljanja (`Think`).
*   **Task Routing:** Agenti sada analiziraju sadržaj datoteke zadatka prije preuzimanja.
*   **Prompt Engineering:** Rukovoditelj je dobio stroge upute da mora *kreirati* datoteke zadataka.
*   **Novi Alat:** Implementiran `move_file`.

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
