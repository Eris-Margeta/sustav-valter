# DNEVNIK PROMJENA SUSTAVA V.A.L.T.E.R.

**OBJEKT:** Repozitorij Izvornog Koda
**ODGOVORNA OSOBA:** Glavni Arhitekt
**FORMAT DATUMA:** DD.MM.YYYY.

Sve značajne promjene na projektu bit će evidentirane u ovom dokumentu.
Format se temelji na principima [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), prilagođen internim standardima TEJL-a.

---


## [2.0.0-DAEMON] - 14.12.2025.

### 🏭 USVOJENO / NOVI POGONI
*   **Arhitektura "Always-On" (Daemon):** Sustav je transformiran iz CLI alata ("one-off") u trajni proces koji radi u pozadini 0-24. Implementirana komanda `valter aktiviraj`.
*   **Vizualna Kontrolna Ploča (TUI):** Implementirano grafičko sučelje koristeći `bubbletea`. Sadrži vizualni prikaz agenata (kućice sa statusima boja) i split-screen logove (Poslovni / Debug).
*   **Protokol Inicijalnog Sastanka:** Implementirana logika "Genesis" sastanka (`valter sastanak`) kojom se registrira Generalni Direktor i kreira njegov ured (`05_LJUDI`).
*   **Komunikacijski Most (H-A-H):** Uspostavljen sustav asinkrone komunikacije putem datoteka (`KANAL_UPRAVA.md`). Sustav automatski detektira odgovore korisnika i reagira na njih.
*   **Dispečer (The Brain):** Implementiran pozadinski proces koji vrti kognitivnu petlju, analizira komunikaciju i delegira zadatke AI agentima dok TUI prikazuje stanje.

### 🔧 MODIFIKACIJE / REVIZIJE
*   **Optimizacija Tokena (Dijeta):** Drastično smanjena potrošnja tokena. Dispečer sada šalje samo stablo datoteka (`GetDirectoryTree`), a agenti koriste novi alat `read_file` samo ako im trebaju detalji.
*   **Zaštita od 429 Grešaka:** Implementiran "Sigurnosni ventil" u kernelu. Ako Google API vrati grešku `Quota Exceeded`, sustav automatski ulazi u "Hlađenje" (60 sekundi) umjesto da se ruši.
*   **Lobotomija Agenta:** Reprogramirana persona Drugar Branimira. Strogo mu je zabranjeno davati prazna obećanja ("Napravit ću to"). Mora izvršiti radnju (alat) prije nego što napiše odgovor.



## [1.1.0-BETA] - 13.12.2025.

### 🏭 USVOJENO / NOVI POGONI
*   **Napredni Optički Sustav (DCTX):** Izvršena kompletna transplantacija modula za vid iz projekta Eris-Code. Sustav sada pamti stanje datoteka (`state.gob`) u sektoru `00_SUSTAV/CACHE`.
    *   *Učinak:* Drastična ušteda tokena. Ako se kod nije mijenjao, Valter ne čita ponovno cijeli projekt već koristi "sjećanje".
*   **Izvršni Udovi (Tools):** Implementirane funkcije `write_file` (pisanje dokumenata) i `run_shell_command` (rad u terminalu) unutar paketa `internal/tools`. Valter sada može fizički djelovati na okolinu.
*   **Kognitivna Petlja (ReAct):** `Brain` modul je nadograđen iz jednostavnog "Chat" modela u petlju *Razmišljanje -> Akcija -> Rezultat*. Valter sada može izvršiti niz radnji (npr. provjeri mapu -> kreiraj fajl -> potvrdi) u jednom upitu.
*   **Institut "Kolegij" (Sub-Agent):** Implementiran alat `sazovi_kolegij` (`RunMeeting`). Omogućuje Rukovoditelju da delegira složene probleme (npr. debugging, istraživanje) sub-agentu koji vrti vlastitu petlju dok ne nađe rješenje.

### 🔧 MODIFIKACIJE / REVIZIJE
*   **Centralna Banka Tokena (Limiter):** Optimiziran sigurnosni buffer sa 15s na 2s radi fluidnijeg rada u lokalnom razvoju, zadržavajući zaštitu od `429` grešaka.
*   **Registracija Alata:** Kreiran `internal/tools/registry.go` koji birokratski ispravno prijavljuje naše Go funkcije AI Provideru (Gemini) kako bi ih ovaj mogao pozivati.

---

## [1.0.0-ALPHA] - 13.12.2025.

### 🏭 USVOJENO / NOVI POGONI
*   **Jezgra (Kernel):** Uspostavljena osnovna arhitektura sustava u programskom jeziku Go (v1.25).
*   **Protokol Genesis:** Implementiran modul za automatsku inicijalizaciju tvrtke (`valter init`), koji kreira **TFS** (TEJL File System) strukturu mapa (`01_UPRAVA`, `02_FINANCIJE`...).
*   **Kognitivna Matrica:** Povezivanje s AI providerima (Google Gemini i OpenRouter) putem `internal/providers` paketa.
*   **Konzultacijski Terminal:** Omogućen interaktivni rad s Drugom Rukovoditeljem putem naredbe `valter consult`.
*   **Sustavna Konfiguracija:** Učitavanje postavki iz `CONFIG.yaml` i sistemskih varijabli okoline (`.zshrc`).
*   **Instalacijska Skripta:** Dodan `install.sh` za automatsku kompilaciju i postavljanje binarne datoteke.

### 🔧 MODIFIKACIJE / REVIZIJE
*   **Optimizacija Očiju (`tools.go`):** Značajno unaprijeđen algoritam za skeniranje datoteka. Sustav sada automatski detektira i ignorira binarne datoteke, `.git` mape i prevelike datoteke radi drastične uštede tokena.
*   **Konfiguracija:** Prebačeno upravljanje ključnim parametrima (`VALTER_MODEL`, `VALTER_PROVIDER`) isključivo na ENV varijable radi sigurnosti i lakše izmjene "u letu".
*   **Vizualni Identitet:** Implementiran `internal/style` paket za retro-futuristički ispis teksta (typewriter efekt, boje jantara i fosfora).

### 🛠️ REMONT / POPRAVCI
*   **Stabilizacija Veze (Rate Limiting):** Riješen problem `429 Quota Exceeded` implementacijom `RateLimiter` modula (Centralna Banka Tokena). Sustav sada inteligentno čeka u redu umjesto da se ruši pod opterećenjem.
*   **Smart Retry:** Dodana logika za automatski ponovni pokušaj slanja upita u slučaju preopterećenja AI providera.
*   **Higijena Konteksta:** Popravljen bug gdje je sustav sam sebi slao binarnu datoteku `valter`, što je uzrokovalo preopterećenje konteksta.

---

## [0.0.1-INIT] - 13.12.2025.
*   Inicijalno postavljanje `go mod` i strukture direktorija.
*   Definicija vizije i misije projekta.

---

**NAPOMENA ARHIVARA:**
*Sve izmjene su provedene sukladno VIZIJI I STRATEGIJI (KLASA: 000-01/25-MASTER).*

**NAPOMENA ARHIVARA:**
*Verzija 2.0.0 predstavlja temeljnu promjenu paradigme. Sustav je sada "živ".*
