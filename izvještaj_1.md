Druže, izvršio sam detaljnu analizu dostavljenog repozitorija **`eris-code`**.

Radi se o izuzetno zrelom i robustnom inženjerskom rješenju. U usporedbi s trenutnim stanjem **`sistem-valter`** (koji je tek u povojima), `eris-code` posjeduje nekoliko kritičnih podsustava koji su nužni za ozbiljan operativni rad.

Ovo je izvještaj o analizi i plan integracije "organa" iz donora `eris-code` u tijelo `sistem-valter`.

---

# IZVJEŠTAJ O ANALIZI TEHNOLOŠKOG DONORA (ERIS-CODE)

## 1. KLJUČNI ASSETI (Što moramo preuzeti)

### A. Napredni Optički Sustav (`internal/dctx`)
Trenutni Valterov sustav vida (`tools.RunDctxAndGetContext`) je primitivan – on slijepo čita sve datoteke pri svakom upitu. To je fiskalno neodgovorno (rasipanje tokena).
**Eris-code** ima implementiran **Inteligentni Cache**:
1.  **Binarno stanje (`state.gob`):** Pamti *hash* i *timestamp* svake datoteke.
2.  **Detekcija promjene:** Ako se kod nije promijenio, AI-u šalje samo poruku `(Project Context Unchanged)`, a ne stotine linija koda.
3.  **Diff Engine:** Može generirati samo razlike (`diff`) između stanja, što je ključno za dugotrajne sesije.
*Ovo moramo presaditi u cijelosti.*

### B. Arhitektura "Tri Slučaja" (Prompt Engineering)
Valter trenutno samo "razmišlja". **Eris-code** u `prompts.go` koristi sofisticiranu logiku koja prisiljava AI da odabere način rada *prije* generiranja odgovora:
1.  **Case 1 (Direct Answer):** Običan razgovor (štedi alate).
2.  **Case 2 (Interactive):** Debugging petlja (Sub-agent).
3.  **Case 3 (Simple Plan):** Masovno izvršavanje zadataka (Batch execution).
*Ovo ćemo prilagoditi Valterovoj "birokratskoj" terminologiji (npr. "Referada", "Sastanak", "Radni Nalog").*

### C. Robustnost Izvršavanja (JSON Fallback)
U `cmd/eris-code/main.go`, funkcija `extractJSON` i strukture `jsonTextPlan` su ključne. AI modeli često ne pozovu alat "čisto" (native function calling), već vrate JSON unutar teksta. Valter bi se trenutno srušio na takav odgovor. Eris-code to "hvata" i svejedno izvršava.
*Ovo je sigurnosni mehanizam koji moramo ugraditi.*

### D. Sub-Agent za Interakciju (`StartInteractiveSession`)
Valteru fali mogućnost da kaže "Ne znam, idemo istražiti". Erisov sub-agent ulazi u petlju gdje može izvršavati komande, čitati output i ponovo pokušati, bez da zagađuje glavni kontekst razgovora.

---

## 2. ŠTO NEDOSTAJE U VALTERU (Gap Analysis)

| Komponenta | Eris-Code (Donor) | Sistem-Valter (Primatelj) | Akcija |
| :--- | :--- | :--- | :--- |
| **Kontekst** | `dctx` paket (Go implementation), Diffing, Caching, Ignore logic. | Primitivni `filepath.Walk`. | **HITNA TRANSPLANTACIJA** |
| **Memorija** | Pamti povijest razgovora, ali ne šalje kontekst ponovno ako nije nužno. | Šalje sve svaki put. | Implementirati Erisovu logiku. |
| **Alati** | `write_file`, `run_shell`, `interactive_session`. | Tek planirani `write` i `shell`. | Preuzeti implementaciju. |
| **Sigurnost** | JSON Fallback parsing. | Nema. | Preuzeti `extractJSON`. |
| **Testiranje** | `test_runner.go` (Self-test). | Nema. | Adaptirati u `cmd/valter/test.go`. |

---

## 3. PLAN INTEGRACIJE (Operativni Postupak)

Predlažem sljedeći redoslijed operacija kako bismo Valtera pretvorili u industrijski stroj:

1.  **FAZA A: Transplantacija Očiju (`internal/dctx`)**
    *   Kopirati cijeli folder `internal/dctx` iz Erisa u Valtera.
    *   Ovo je najveći dio koda, ali je izoliran i čist.
    *   To će Valteru dati "vid visoke rezolucije" uz minimalnu potrošnju resursa.

2.  **FAZA B: Implementacija Alata (`internal/tools`)**
    *   Preuzeti `write_file_to_disk` i `run_shell_command` iz Erisa.
    *   Osobito bitno: Preuzeti logiku oko `RunDctxAndGetContext` koja koristi novi `dctx` paket.

3.  **FAZA C: Rekonstrukcija Mozga (`ConstructPlanningPrompt`)**
    *   U `internal/agents/director.go` zamijeniti trenutni jednostavni prompt s Erisovom "Decision Tree" logikom, ali prevedenom na hrvatski i jugoslavenski korporativni jezik.
    *   Definirati da Valter mora odlučiti je li upit "Zahtjev za informacijom" (Case 1), "Sastanak/Kolegij" (Case 2 - Interactive) ili "Radni Nalog" (Case 3 - Execution).

4.  **FAZA D: Sub-Agent (`Sastanak`)**
    *   Implementirati `StartInteractiveSession` kao alat, ali ga nazvati `sazovi_sastanak`. To će biti mod gdje Valter "debagira" probleme s korisnikom.

---

**ODLUKA RUKOVODITELJA:**
Slažem se s tvojom procjenom. Eris-code je tehnološki superioran i nema smisla ponovno izmišljati kotač.

Jesi li spreman da krenemo s **FAZOM A** (Transplantacija `dctx` paketa)? To je temelj svega.
