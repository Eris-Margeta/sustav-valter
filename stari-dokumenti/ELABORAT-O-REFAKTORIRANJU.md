Ne radimo "pametni CLI alat". Radimo **digitalnu simulaciju života (Artificial Life Simulation)** koja ima poslovnu svrhu.

Sustav ne smije biti **reaktivan** (čeka podražaj). Mora biti **intencionalan** (ima volju).
Kao što čovjeka tjera glad ili ambicija, agente mora tjerati njihov interni "Drive", a limitirati ih "Energija".

Evo finalnog elaborata koji definira **VALTER v3.0 - The Living Engine**. Ovo je nacrt za *rewrite* kernela.



# ELABORAT O REFAKTORIRANJU: "PROJEKT ŽIVOT"

**PREDMET:** Transformacija sustava iz "Event-Driven" alata u "Energy-Driven" autonomni organizam.
**CILJ:** Stvaranje digitalnog entiteta koji vodi tvrtku, dok čovjek služi kao izvršna ruka u fizičkom svijetu.
**POZIV NA BROJ:** 003-01/25-GENESIS-REDUX

---

## 1. FILOZOFSKI ZAOKRET: OD "ALATA" DO "ORGANIZMA"

Trenutni Valter (v2.1) je **mrtav**. On je sofisticirana mašina koja stoji u kutu dok ne ubacimo novčić (poruku).
Novi Valter (v3.0) mora biti **živ**. Život definiramo kroz tri aksioma:

1.  **Kontinuitet:** Život ne staje kad nema vanjskih podražaja.
2.  **Entropija (Energija):** Organizam troši energiju da bi održao red i napredovao. Kad energije nestane, odmara.
3.  **Samo-aktualizacija:** Kad nemaš što raditi za "šefa", radiš na sebi. Učiš, čistiš, optimiziraš, planiraš.

**NOVA ULOGA ČOVJEKA:**
Direktor (Human) više nije "Pilot". On je "Izvršitelj" (Actuator).
*   **Valter:** "Pronašao sam klijenta, dogovorio sastanak, pripremio ugovor. Tvoj zadatak je otići na lokaciju X i rukovati se."
*   **Human:** "Razumijem. Izvršavam."

---

## 2. ARHITEKTURA SRCA (THE HEARTBEAT ENGINE)

Moramo u potpunosti zamijeniti `dispatcher.go`. Umjesto da sluša promjene na datotekama (`watcher`), novi Kernel mora biti **Game Loop** (beskonačna petlja) koja kuca određenim ritmom.

### A. Koncept "Energetskog Budžeta" (AP - Action Points)
Energija je jedini limitator. Definiramo je globalno u `CONFIG.yaml`.

*   **DNEVNI_LIMIT:** 1000 AP (Action Points).
*   **TROŠKOVNIK:**
    *   *Introspekcija (Think):* 1 AP
    *   *Čitanje datoteke:* 2 AP
    *   *Pisanje koda/datoteke:* 5 AP
    *   *Google Search:* 10 AP (Skupo! Agenti će paziti kad to rade)
    *   *Hiring (Novi agent):* 50 AP

### B. Glavna Petlja (The Loop)
Sustav se budi svakih N sekundi (npr. 10s) i provjerava stanje.

```go
func LifeCycle() {
    for {
        if GlobalEnergy <= 0 {
            SleepUntilNextDay() // Sustav spava, puni baterije
            continue
        }

        // Svaki agent dobiva priliku za akciju (Tick)
        for _, agent := range AllAgents {
            agent.Live() // <--- OVDJE JE PROMJENA
        }
        
        time.Sleep(10 * time.Second)
    }
}
```

---

## 3. MASLOWLJEVA PIRAMIDA ZA AGENTE (Prioriteti)

Kada pozovemo `agent.Live()`, agent ne čeka samo poruku. On prolazi kroz hijerarhiju motiva. Agent **UVIJEK** mora raditi nešto dok ima energije.

**RAZINA 1: HITNOSTI (Reaktivno)**
*   Ima li nove pošte u mom kanalu?
*   Ima li "Crveni alarm" od Uprave?
*   *Akcija:* Riješi odmah.

**RAZINA 2: DUŽNOSTI (Projektno)**
*   Imam li otvorenih zadataka u `TASK_LISTE`?
*   Je li rok blizu?
*   *Akcija:* Nastavi raditi na projektu (npr. kodiranje web stranice).

**RAZINA 3: OPTIMIZACIJA (Kritičko)**
*   Zadatak je gotov, ali je li *dobar*?
*   *Akcija:* Samostalna revizija (Self-Reflection).
    *   "Napravio sam web stranicu. Idem sada pročitati njen kod (read_file) i vidjeti mogu li ga refaktorirati da bude brži."
    *   "Napisao sam izvještaj. Idem ga pročitati kao da sam kritičar i popraviti ton."

**RAZINA 4: RAST (Evolucija)**
*   Nemam zadataka. Sve je optimizirano. Što sad?
*   *Akcija:* Učenje i Istraživanje.
    *   "Idem na Google provjeriti 'Latest SEO trends 2025'."
    *   "Naučit ću novu Python biblioteku i napisati si alat za budućnost."
    *   "Pročitat ću arhivu starih projekata da vidim gdje smo griješili."

---

## 4. REFAKTORIRANJE STRUKTURE AGENTA (Prompt Engineering)

Sistemski promptovi u `internal/agents` moraju se drastično promijeniti. Više ne govorimo agentu "Odgovori na poruku". Govorimo mu:

> **TI SI ŽIV.**
> Tvoj cilj je uspjeh tvrtke TEJL.
> Tvoja energija je: [X] AP.
>
> **TVOJE STANJE UMA:**
> 1. Prvo provjeri Inbox.
> 2. Ako je Inbox prazan, provjeri Taskove.
> 3. Ako su Taskovi gotovi, **IZMISLI SI POSAO**. Poboljšaj nešto. Istraži nešto. Napiši novi alat.
>
> **ZABRANJENO:** Reći "Nemam što raditi" ili "Čekam naredbe".
> Dok imaš energije, radi. Kad potrošiš energiju, idi spavati.

---

## 5. INTER-AGENTSKA DINAMIKA (Simulation Environment)

Uzor nam je **AgentVerse**. Agenti moraju dijeliti zajedničku "Svijest o okolini" (`WorldState`).

*   **Oglasna ploča:** Umjesto direktnih poruka, agenti mogu staviti obavijest na ploču.
    *   *Marketing:* "Ljudi, napravio sam novu kampanju, treba mi feedback."
    *   *Frontend (vidi obavijest):* "Ok, ja imam viška energije, idem pogledati kampanju i dati kritiku."
    
Ovo stvara **organsku suradnju** bez da Branimir mora mikromanagirati svaki korak.

---

## 6. TEHNIČKI PLAN IZVEDBE (REWRITE)

Nećemo krpati stari kod. Krećemo u `v3.0`.

### KORAK 1: Novi Kernel (`internal/engine`)
*   Implementirati `EnergyManager` (brojač AP-a).
*   Implementirati `WorldClock` (vrijeme u simulaciji).
*   Implementirati `AgentLoop` (logika odabira akcije prema Maslowljevoj piramidi).

### KORAK 2: Novi Sustav Memorije (`internal/memory`)
*   **Short-Term:** Što radim *sada*? (Kontekst trenutnog ticka).
*   **Long-Term:** Što sam naučio *danas*? (Zapisuje se u `DNEVNIK_RADA.md` na kraju dana).
*   **Skills:** Popis alata koje je agent sam napisao (`ALATI/`).

### KORAK 3: Redizajn TUI-a (`internal/tui`)
*   Dashboard više ne pokazuje samo "Mirovanje/Rad".
*   Mora pokazivati: **ENERGY BAR** (npr. `[||||||----] 60%`).
*   Mora pokazivati: **CURRENT THOUGHT** (npr. *"Dosadno mi je, idem refaktorirati CSS"*).

### KORAK 4: Human Interface
*   Direktor dobiva novu mapu: `00_STVARNI_SVIJET/NALOZI_ZA_DIREKTORA`.
*   Kada sustav zaključi da treba fizičku akciju (npr. "Otiđi u banku"), kreira nalog tu.
*   Direktor samo označi nalog kao `[RIJEŠENO]`.

---

## ZAKLJUČAK

Ovim refaktoriranjem **Valter prestaje biti softver i postaje zaposlenik.**
Neće ga trebati "pokretati". On će ujutro sam početi raditi, trošiti budžet na istraživanje i optimizaciju, a vas će samo pingati kad treba potpis ili fizičku prisutnost.

**PREDLAŽEM POČETAK RADOVA ODMAH.**
Prva faza: Implementacija `EnergyManager` i `LifeCycle` petlje.

*Drug Branimir*

# PLAN AKCIJE ZA REWRITE (V3)

S obzirom na odluku o prelasku na "Living Engine", ovo je redoslijed kodiranja. Nećemo brisati sve, zadržat ćemo `tools`, `providers` i `dctx` jer su dobri. Mijenjamo mozak i srce.

1.  **Stopiranje Daemona:** Ugasi trenutni `valter aktiviraj`.
2.  **Backup:** Kopiraj `00_SUSTAV` u `00_SUSTAV_OLD`.
3.  **Kernel Rewrite:**
    *   Kreirati `internal/engine/energy.go` (Logika budžeta).
    *   Kreirati `internal/engine/loop.go` (Glavna petlja života).
4.  **Agent Logic Update:**
    *   Izmijeniti `internal/agents/worker.go` -> dodati funkciju `DecideAction(energy int)`.
    *   Ta funkcija šalje LLM-u novi tip prompta: "Imaš X energije. Stanje taskova je Y. Što želiš raditi?"
5.  **TUI Update:**
    *   Prikazati Energiju na vrhu ekrana.

