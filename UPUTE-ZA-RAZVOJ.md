# UPUTE ZA RAZVOJ I STANDARDIZACIJU SUSTAVA (V.A.L.T.E.R.)

**RADNA ORGANIZACIJA:** TEJL - Sektor za Kibernetiku
**DOKUMENT:** Tehnički Standardi i Operativne Procedure
**KLASA:** 005-02/25-DEV
**STATUS:** OBVEZUJUĆE ZA SVE INŽENJERE

---

## I. IDEOLOŠKI OKVIR I FILOZOFIJA

Sustav **VALTER** (Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj) nije "chatbot" niti igračka. To je **Digitalni Rukovoditelj**.

Prilikom pisanja programskog koda, inženjer se mora voditi sljedećim načelima:

1.  **Digitalni Brutalizam:** Kod mora biti robustan, jednostavan i funkcionalan. Preferiramo sirovu snagu standardne biblioteke nad "šminkerskim" vanjskim frameworkovima.
2.  **Hijerarhija i Red:** Zna se tko je Kernel (mozak), a tko su Alati (ruke). Moduli ne smiju preskakati lanac zapovijedanja.
3.  **Fiskalna Odgovornost:** Svaki token poslan AI provideru košta radni narod novaca. Optimizacija konteksta (`dctx`) je patriotska dužnost.
4.  **Transparentnost:** Sustav ne koristi skriven baze podataka. Sve se piše u **TFS** (TEJL File System) u čitljivom tekstualnom obliku (`.md`, `.yaml`, `.txt`).

---

## II. TEHNOLOŠKI STANDARD

*   **Jezik:** Go (Golang) v1.25+
*   **Arhitektura:** Modularni Monolit (Modular Monolith).
*   **Baza Podataka:** Datotečni sustav (Filesystem-as-a-Database).
*   **AI Veza:** Google Gemini (Primarno) / OpenRouter (Sekundarno).

---

## III. STRUKTURA IZVORNOG KODA (PLAN GRADA)

```text
/cmd
  /valter          # Glavna ulazna točka (Main). Ovdje nema biznis logike.
/internal
  /kernel          # Mozak. Rate Limiter, AI Klijent, Orkestracija.
  /agents          # Osobnosti (Prompts). Definicije "Drugarice Milke", "Branimira".
  /genesis         # Protokol stvaranja. Inicijalizacija TFS-a.
  /tools           # Ruke i Oči. I/O operacije, dctx skener, shell executor.
  /config          # Učitavanje varijabli okoline i YAML konfiguracije.
  /style           # Vizualni identitet (Boje, Typewriter efekt).
```

---

## IV. PRAVILA KODIRANJA (CODING STANDARDS)

### 4.1. Imenovanje
*   Koristite jasna, opisna imena na engleskom jeziku radi kompatibilnosti, ali komentare pišite s razumijevanjem konteksta.
*   **ZABRANJENO:** `x`, `y`, `data`, `tmp`.
*   **DOZVOLJENO:** `companyName`, `fiscalParameters`, `payrollBuffer`.

### 4.2. Rukovanje Greškama (Error Handling)
U sustavu VALTER, greška nije "bug", greška je **zastoj u proizvodnji**.
*   Nikada ne ignoriraj grešku (`_`).
*   Greške moraju biti deskriptivne.
    *   *Loše:* `return err`
    *   *Dobro:* `return fmt.Errorf("kritična greška pri učitavanju fiskalnih parametara: %w", err)`
*   Ako je greška fatalna za rad sustava, koristi `style.Typewriter(style.ValterRed, ...)` i ugasi proces.

### 4.3. Logging i Ispis
Sustav komunicira s korisnikom putem terminala u retro stilu.
*   Za sistemske poruke koristi `style.SystemLog("TAG", "Poruka")`.
*   Za razgovor s korisnikom koristi `style.Typewriter`.
*   Ne koristi `fmt.Println` za sirovi debug osim ako nije privremeno.

---

## V. PROTOKOL ZA DODAVANJE NOVIH MOGUĆNOSTI

Kada inženjer želi dodati novu funkcionalnost (npr. Agent za Skladište), slijedi ovaj protokol:

1.  **Definicija (Agents):** Kreiraj `internal/agents/warehouse.go` i definiraj `SystemPrompt` (Persona: Skladištar Mate).
2.  **Alati (Tools):** Ako Mate treba provjeriti stanje zaliha, dodaj funkciju u `internal/tools/inventory.go`.
3.  **Registracija:** Prijavi novog agenta u Kernelu (kada implementiramo router).
4.  **TFS:** Ažuriraj `internal/genesis/boot.go` da kreira folder `05_SKLADISTE`.

---

## VI. SIGURNOST I OPTIMIZACIJA

### 6.1. Centralna Banka Tokena (Rate Limiting)
*   Svaki poziv prema AI provideru MORA proći kroz `kernel.Limiter`.
*   Zaobilaženje limitera smatra se teškom povredom radne discipline.

### 6.2. Higijena Konteksta (Context Hygiene)
*   Prije slanja podataka AI-u, `internal/tools/tools.go` mora očistiti sve binarne datoteke i irelevantne mape (`node_modules`, `.git`).
*   Što manje tokena pošaljemo, to je VALTER brži i jeftiniji.

### 6.3. Likvidatura (Human-in-the-Loop)
*   VALTER ne smije samostalno izvršavati destruktivne akcije (slanje novca, brisanje baze).
*   Takve akcije moraju rezultirati kreiranjem datoteke u `98_PROTOKOL/ZA_ODOBRENJE`.

---

## VII. GIT PROCEDURA

1.  Glavna grana je `master`. Ona predstavlja "Proizvodni Pogon".
2.  Svaka nova funkcionalnost razvija se u zasebnoj grani (`feature/novi-modul`).
3.  Commit poruke moraju biti jasne:
    *   `feat: dodan agent za financije`
    *   `fix: ispravljen bug u dctx skeneru`
    *   `docs: ažuriran statut tvrtke`

---

**ODOBRIO:**
Drug Eris, Glavni Arhitekt Sustava

**SMRT BAGOVIMA - SLOBODA KODU!**
