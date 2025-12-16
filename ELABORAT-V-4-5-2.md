
Ovaj dokument služi kao precizan plan i uputa za programiranje. Analizira trenutno stanje, definira ciljeve i daje točne korake za izmjenu svake potrebne datoteke.

Evo traženog elaborata.

---
# ELABORAT OPTIMIZACIJE SUSTAVA V.A.L.T.E.R. v4.5.6

**PREDMET:** Racionalizacija resursa i poboljšanje korisničkog sučelja
**DATUM:** 17.12.2025.
**AUTOR:** Glavni Arhitekt

## 1. UVOD I ANALIZA STANJA

Nakon uspješne inicijalizacije sustava u verziji 4.5.5, provedena je prva operativna simulacija. Analiza Vaših zapažanja i priloženih `DIRCONTXT` podataka potvrđuje da je osnovna logika sustava (delegiranje, zapošljavanje, izvršavanje zadataka) **ispravna i funkcionalna**. Rukovoditelj (COO) uspješno interpretira i izvršava kompleksne inicijalne naredbe.

Međutim, uočeni su ključni nedostaci koji umanjuju efikasnost i upotrebljivost sustava:

1.  **Problem #1: Nerealistična Potrošnja Energije (AP):** Sustav troši energiju za svaki "misaoni" ciklus, a ne samo za stvarne API pozive. To dovodi do rapidnog pražnjenja dnevnog budžeta pri izvršavanju složenijih, višestepenih naredbi, iako je broj vanjskih API poziva relativno malen.

2.  **Problem #2: Nefunkcionalna TUI Navigacija:** Logika fokusa na polje za unos teksta u F2 tabu (Komunikacija) blokira globalne prečace, uključujući i navigaciju između agenata strelicama, što čini sučelje teškim za korištenje.

3.  **Problem #3: Nedostatak Alata za Testiranje:** Ne postoji brz način za dodavanje energije u sustav tijekom testiranja, što usporava razvoj i verifikaciju dugotrajnih procesa.

## 2. CILJEVI OPTIMIZACIJE ZA VERZIJU 4.5.6

Na temelju analize, definirani su sljedeći ciljevi:

1.  **Racionalizirati potrošnju resursa:** Promijeniti model potrošnje energije tako da se naplaćuju samo stvarni API pozivi, a ne interni misaoni procesi. Cilj je `1 API poziv = 1 AP`.
2.  **Poboljšati korisničko iskustvo (UX) u Komandnom Mostu:** Implementirati intuitivnu i standardnu navigaciju koja ne ulazi u konflikt s unosom teksta.
3.  **Ubrzati proces testiranja:** Omogućiti developeru (Vama) dodavanje energije "u letu" putem jednostavnog prečaca na tipkovnici.

## 3. DETALJAN TEHNIČKI PLAN IMPLEMENTACIJE

### ZADATAK 1: Racionalizacija Sustava Energije

Ovo je fundamentalna promjena koja zahtijeva izmjene na tri ključne lokacije.

*   **Datoteka 1: `internal/world/types.go`**
    *   **Akcija:** Promijeniti vrijednosti konstanti.
    *   **Izmjena:**
        *   Postaviti `const CostThink = 0`.
        *   Uvesti novu konstantu `const CostAPICall = 1`.

*   **Datoteka 2: `internal/kernel/brain.go`**
    *   **Akcija:** Premjestiti logiku potrošnje energije.
    *   **Izmjena:**
        *   Pronaći liniju `if !world.SpendEnergy("THINK")` koja se nalazi **unutar** `for` petlje funkcije `Think`.
        *   **Obrisati** tu liniju.
        *   Na sam **početak** funkcije `Think`, prije `for` petlje, dodati novi blok za naplatu:
            ```go
            if !world.SpendEnergy("APICall") {
                return "Prekid: Nema dovoljno energije za pokretanje kognitivnog procesa.", nil
            }
            ```

### ZADATAK 2: Implementacija Alata za Testiranje (Dodavanje Energije)

*   **Datoteka 1: `internal/world/state.go`**
    *   **Akcija:** Dodati novu funkciju za manipulaciju energijom.
    *   **Izmjena:** Kreirati novu javnu funkciju:
        ```go
        func AddEnergy(amount int) {
            stateMutex.Lock()
            defer stateMutex.Unlock()
            if current != nil {
                current.Energy.CurrentAP += amount
                if current.Energy.CurrentAP > current.Energy.MaxAP {
                    current.Energy.CurrentAP = current.Energy.MaxAP
                }
                saveState()
                style.SystemLog("DEBUG", fmt.Sprintf("Dodano %d AP. Trenutno stanje: %d AP", amount, current.Energy.CurrentAP))
            }
        }
        ```

*   **Datoteka 2: `internal/tui/dashboard.go`**
    *   **Akcija:** Dodati prečac za pozivanje nove funkcije.
    *   **Izmjena:** Unutar glavne `Update` funkcije, u `switch msg := msg.(type)` bloku za `tea.KeyMsg`, dodati novi `case` unutar `switch msg.String()` koji se provjerava **prije** provjere fokusa:
        ```go
        case "+":
            world.AddEnergy(100)
            return m, nil // Vrati se odmah
        ```

### ZADATAK 3: Remont TUI Navigacije

*   **Datoteka: `internal/tui/dashboard.go`**
    *   **Akcija:** Potpuno restrukturirati logiku za obradu tipki.
    *   **Izmjena:**
        1.  U glavnoj `Update` funkciji, unutar `switch msg.String()`, **ukloniti** `case "up"` i `case "down"`.
        2.  Dodati nove prečace za promjenu agenta, koji će raditi neovisno o fokusu:
            ```go
            case "ctrl+j", "ctrl+down":
                if m.ActiveTab == 1 {
                    m.SelectedAgent = min(len(m.AgentsList)-1, m.SelectedAgent+1)
                    m.loadChat()
                }
            case "ctrl+k", "ctrl+up":
                if m.ActiveTab == 1 {
                    m.SelectedAgent = max(0, m.SelectedAgent-1)
                    m.loadChat()
                }
            ```
        3.  Osigurati da se `up` i `down` tipke proslijede `textarea` komponenti kada je ona u fokusu, kako bi se omogućilo kretanje kursora unutar teksta. Postojeća logika to već implicitno radi, ali moramo osigurati da se ne presreću nigdje drugdje.

## 4. REDOSLIJED IZMJENA

Preporučuje se sljedeći redoslijed kako bi se osigurala konzistentnost:

1.  Izmijeniti `internal/world/types.go` (Definicija novog modela energije).
2.  Izmijeniti `internal/world/state.go` (Dodavanje funkcije za energiju).
3.  Izmijeniti `internal/kernel/brain.go` (Primjena novog modela potrošnje).
4.  Izmijeniti `internal/tui/dashboard.go` (Implementacija TUI poboljšanja i hotkey-a).

## 5. OČEKIVANI REZULTAT

Nakon implementacije verzije 4.5.6, sustav će biti:
*   **Ekonomičniji:** Trošit će značajno manje energije, omogućavajući duži i kompleksniji rad unutar dnevnog budžeta.
*   **Upotrebljiviji:** Komandni Most će biti intuitivan za korištenje, s jasnom podjelom između navigacije i unosa teksta.
*   **Fleksibilniji za Testiranje:** Omogućit će Vam da po potrebi "dopunite" energiju sustava i nastavite s promatranjem rada bez prekida.

---

Molim Vas, potvrdite s **"KRENI"** kada budete spremni započeti s implementacijom ovog plana.
