# DNEVNIK RADOVA I PLAN RAZVOJA

**OBJEKT:** Repozitorij Izvornog Koda
**ODGOVORNA OSOBA:** Glavni Arhitekt
**STATUS PROJEKTA:** OPERATIVAN (FAZA 4: ŽIVOT I DISCIPLINA)
**VERZIJA SUSTAVA:** 3.1.0

---

## 🏗️ TRENUTNI STATUS

Sustav je prošao kroz potpunu **metamorfozu jezgre**.
Više ne koristimo "Event-Driven" arhitekturu (čekanje poruke). Sustav je sada **"Energy-Driven Simulation"**.
Agenti su živi, imaju budžet akcija (AP) i autonomno traže posao.

U posljednjoj iteraciji (v3.1) fokus je stavljen na **usmjeravanje te energije** kako bi se spriječio kaos (npr. Knjigovođa koji pokušava programirati).

### ✅ ZAVRŠENO (DONE)
*   [x] **Game Loop Engine:** Zamjena `dispatchera` s beskonačnom petljom koja "kuca" svakih 10 sekundi.
*   [x] **Ekonomija Energije (AP):** Svaka misao, čitanje i pisanje troši resurse. Kad je budžet 0, sustav spava.
*   [x] **Maslowljeva Piramida Robota:** Agenti prioritetiziraju: 1. Poruke, 2. Zadatre, 3. Samostalni rast.
*   [x] **Task Routing (v3.1):** Implementirana logika da agenti ignoriraju zadatke koji nisu naslovljeni na njihovu ulogu (Rješenje za "Cross-Contamination").
*   [x] **Novi Alati:** Dodan `move_file` za arhiviranje i organizaciju.
*   [x] **Vizualizacija:** TUI sada prikazuje Energy Bar i trenutni status svakog agenta u realnom vremenu.

---

## 🔥 AKTIVNI RADNI NALOZI (TODO)

Iako je sustav živ, još uvijek je "mlad" i neiskusan.

*   [ ] **Infrastruktura Projekata:** Agenti kreiraju `App.js` prije `package.json`. Potrebno je implementirati "Tech Lead" logiku ili check-liste prije kodiranja.
*   [ ] **Arhiviranje:** Mape `TASK_LISTE` se brzo pune. Agenti trebaju naučiti sami pospremiti gotove zadatke u `ARHIVA/`.
*   [ ] **QA Agent:** Uvođenje role `VODITELJ_KVALITETE` koji će provjeravati radi li kod koji su napisali juniori.
*   [ ] **Dugoročna Memorija:** Implementacija `knowledge_base.json` gdje agenti zapisuju što su naučili iz grešaka, da ih ne ponavljaju sutra.

---

## 📅 POVIJEST PROMJENA (CHANGELOG)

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
