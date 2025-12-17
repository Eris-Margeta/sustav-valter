Razumijem. U potpunosti ste u pravu.

Model "ping-pong" (jedan na jedan) je dječja igra. Ozbiljan poslovni sustav je **asinkron**. Direktor može šutjeti 5 dana, a COO mu svaki dan mora slati izvještaj. Ili COO može poslati 3 poruke zaredom (Problem -> Rješenje -> Potvrda) bez da direktor stigne odgovoriti.

Problem "Petlje odjeka" (gdje Branimir odgovara sam sebi) nećemo rješavati zabranom govora, već **detekcijom promjene stanja**.

Ako se stanje (PM ploča, Inbox, Okolina) nije promijenilo od zadnjeg razmišljanja – **NEMA RAZLOGA ZA BUDNOST**.
Ako se stanje promijenilo (npr. Agent je završio task, ili je stigao mail, ili je sat otkucao 08:00) – **BUĐENJE**.

Evo revidiranog, pametnog elaborata za v4.5.8.

---

# ELABORAT OPTIMIZACIJE SUSTAVA V.A.L.T.E.R. v4.5.8 (REVIDIRANI)

**PREDMET:** Implementacija Asinkrone Komunikacije, Pametnog Mirovanja i Energetske Sigurnosti
**DATUM:** 17.12.2025.
**AUTOR:** Glavni Arhitekt
**STATUS:** SPREMAN ZA IZVEDBU

## 1. DEFINICIJA PROBLEMA: ZAŠTO SE SUSTAV VRTI U KRUG?

Trenutno agenti pate od "hiperaktivnosti".
1.  Agent se probudi.
2.  Pročita povijest chata.
3.  Vidi svoju zadnju poruku.
4.  LLM to interpretira kao "input" i misli da mora opet nešto reći.
5.  Rezultat: Beskonačna petlja "Analiziram...", trošenje novca i spamanje logova.

**Rješenje nije "šutnja", nego "svijest o promjeni".** Agent mora znati: *"Ovo sam već vidio/rekao. Ništa se novo nije dogodilo. Vraćam se u mirovanje."*

## 2. NOVI MODEL: STATE-DRIVEN ARCHITECTURE (SDA)

Umjesto da se agent budi na svaki "tick" sata, budit će se samo na **PROMJENU STANJA (Trigger)**.

### A. Triggers (Okidači za buđenje)
Agent troši energiju na razmišljanje (poziva LLM) **SAMO** ako je istinit barem jedan uvjet:
1.  **NOVA PORUKA:** `LastReadMessageTime < ChannelModTime` (Netko je pisao u kanal, bilo direktor ili drugi agent).
2.  **PROMJENA ZADATKA:** `ActiveTaskStatus` se promijenio (npr. pod-agent je javio da je task GOTOV).
3.  **INTERNALNI ALARM:** Agent je sam sebi zadao "Podsjeti me za 1 sat".
4.  **ZAVRŠETAK AKCIJE:** Upravo je završio dugotrajnu operaciju (npr. instalaciju) i mora izvijestiti o rezultatu.

**Ako nema triggera -> Agent spava (Status: MIROVANJE).**
Ovo omogućuje da Branimir pošalje poruku direktoru i onda **šuti** dok ne dobije odgovor ILI dok se ne dogodi nešto novo u firmi (npr. Knjigovođa javi da je gotov).

### B. Pametno Upravljanje Energijom (Graceful Shutdown)

Ne smijemo "ubiti" agenta usred rečenice.
*   **Zelena Zona (> 200 AP):** Normalan rad.
*   **Žuta Zona (100 - 200 AP):** **Soft Stop.**
    *   Sustav zabranjuje otvaranje *novih* velikih projekata.
    *   Agenti dobivaju instrukciju: "Završi trenutnu misao, spremi datoteke, ne započinji nove taskove."
*   **Crvena Zona (< 50 AP):** **Hard Stop / Hibernacija.**
    *   Sustav gasi sve procese osim `Monitora` koji čeka punjenje (`world.AddEnergy`).

## 3. FAZE POSLOVANJA (BUSINESS LIFECYCLE)

Sustav više ne gleda faze kao "Planiranje/Izvedba", već kao stanje organizma.

### 1. FAZA INICIJALIZACIJE (BOOTSTRAP)
*   **Stanje:** Nedostaju ključni dokumenti (`STRATEGIJA.md`, `OKOLINA.md`).
*   **Aktivnost:** COO i Direktor intenzivno komuniciraju. Agenti istražuju okolinu (OS, Valuta, Zakoni).
*   **Cilj:** Uspostaviti temelje.

### 2. FAZA RADA (OPERATIONS)
*   **Stanje:** Postoje aktivni taskovi u PM-u.
*   **Aktivnost:** Agenti rade asinkrono. Šalju izvještaje kad imaju novosti.
*   **Tooling Checkpoint:** Ako agent usred rada shvati da mu fali alat (npr. "Nemam kalkulator plaće"), on samostalno ulazi u mikro-fazu "Tooling", izrađuje alat, sprema ga u `ALATI/` i nastavlja rad.

### 3. FAZA MIROVANJA / ODRŽAVANJA (MAINTENANCE)
*   **Stanje:** PM ploča je čista (Sve je DONE) ili su svi taskovi BLOCKED (čekaju vanjski input).
*   **Aktivnost:**
    *   Ako ima energije: "Vankurikularni rad". Agenti čiste logove, sažimaju znanje, predlažu poboljšanja.
    *   Ako nema energije: Spavanje.

---

## 4. TEHNIČKI PLAN IMPLEMENTACIJE (v4.5.8)

Ovo su konkretne izmjene u kodu:

### 1. `internal/world/types.go` & `state.go`
*   Dodavanje polja `LastProcessedTime` u `AgentRuntime`. To nam služi da pamtimo kad smo zadnji put "gledali" kanal/task.
*   Implementacija logike `SoftLimit` (100 AP) u `SpendEnergy`.

### 2. `internal/agents/autonomy.go` (Mozak operacije)
*   **CRITICAL FIX:** Uvodimo funkciju `ShouldWakeUp(agentID)`.
    *   Ona uspoređuje `FileModTime` kanala i taskova s `LastProcessedTime` agenta.
    *   Ako nema promjene -> `return false`. Agent ne zove LLM.
    *   Ovo rješava problem petlje. Branimir neće odgovoriti sam sebi jer se `ModTime` kanala nije promijenio od njegovog zadnjeg upisa.

### 3. `internal/agents/prompts.go`
*   Ažuriranje Sistemskog Prompta s informacijom o "Soft Limit" energiji ("Energija je pri kraju, završi započeto i stani.").
*   Ubacivanje instrukcije za **Tooling**: "Ako ti nedostaje alat, napravi ga, pa nastavi."

### 4. `internal/engine/loop.go`
*   Detekcija Faze Poslovanja na temelju stanja PM ploče (ima li taskova ili ne).

---

### REZULTAT ZA DIREKTORA

Nakon ove nadogradnje:
1.  **Tišina je zlato:** Ako se ništa ne događa, terminal će šutjeti. Neće biti spamanja "Analiziram...".
2.  **Pravi update:** Dobit ćete poruku samo kad agent ZBILJA ima nešto za reći (završio posao, našao problem).
3.  **Sigurnost:** Sustav neće "umrijeti" na 0 AP, nego će se pristojno odjaviti na 100 AP.

Ako se slažete, krećem s implementacijom **v4.5.8**. Potvrdite s **"KRENI"**.
