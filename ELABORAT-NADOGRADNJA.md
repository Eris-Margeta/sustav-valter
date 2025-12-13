# ELABORAT O NADOGRADNJI SUSTAVA V.A.L.T.E.R. (VERZIJA 4.0 - FINAL)

**PREDMET:** Transformacija sustava u Autonomni Sistemski Entitet s H-A-H komunikacijom
**KLASA:** 003-01/25-MASTER-FINAL
**STATUS:** ODOBRENO ZA IMPLEMENTACIJU (ZAKON)
**NAPOMENA:** Ovaj dokument zamjenjuje sve prethodne verzije. Sadrži striktne upute Rukovoditelja.

---

## I. TEMELJNA DOKTRINA

Sustav VALTER prelazi u **Režim Trajnog Djelovanja (Always-On Daemon)**.
On nije alat. On je **Digitalna Tvrtka**. Ima svoje radno vrijeme, hijerarhiju i autonomiju.

Komunikacija se odvija po principu **H-A-H (Hijerarhijsko-Asinkroni Hibrid)**:
*   **Hijerarhija:** Direktor komunicira **ISKLJUČIVO** s Upravom (Branimirom). Branimir delegira dalje (Milki, Inženjerima).
*   **Asinkronost:** Nema instant chata. Poruke su dokumenti. Ne mora se odgovoriti odmah.
*   **Autonomija:** Agenti sami traže znanje i alate. Čovjek se zove samo kad sustav stane.

---

## II. SUSTAV KOMANDI

### 1. `valter pokreni` (zamjenjuje `init`)
*   **Funkcija:** Genesis protokol.
*   **Sigurnost:** Ako tvrtka već postoji, sustav **MORA** jasno upozoriti korisnika da će prepisati konfiguraciju i tražiti eksplicitnu potvrdu. Postojeća arhiva se ne briše.

### 2. `valter aktiviraj` (zamjenjuje `consult`)
*   **Funkcija:** Glavni pogon. Pokreće Daemon proces koji radi 0-24. Drži terminal zauzetim.
*   **Centralni Red (The Queue):** Svi zahtjevi agenata prema AI-u se redaju u striktni niz (Queue) kako bi se poštovao RPM limit.
*   **SUČELJE (TUI - Dashboard):**
    *   Nema tekstualnog unosa/chata.
    *   **Grafički prikaz:** "Kućice" za svakog agenta i čovjeka.
    *   **Statusi (Boje):**
        *   🟩 **ZELENO:** Mirovanje (Nema aktivnosti).
        *   🟨 **ŽUTO:** Komunikacija (Agent je poslao poruku u zadnjih 30 min ili čeka odgovor).
        *   🟦 **PLAVO:** Rad (Procesiranje, učenje, računanje).
        *   🟥 **CRVENO:** Greška / Blokada.
    *   **Log Panel:** Unutar svake "kućice" vide se zadnje 3-4 linije loga aktivnosti tog agenta (npr. "Milka: Računam PDV").
    *   **Debug Log:** Postoji skriveni fajl `.valter_debug.log` (u `.valterignore`) gdje se piše apsolutno sve.

### 3. `valter status` (Prošireni izvještaj)
*   **Funkcija:** Daje trenutni presjek stanja (pokreće se u drugom terminalu).
*   **Sadržaj:**
    *   **Uptime:** Koliko dugo je `valter aktiviraj` pokrenut (Dana:Sati).
    *   **Status Agenata:**
        *   *Milka:* "Status: Čeka odgovor od Erisa (2h). Zadatak: Obračun."
        *   *Branimir:* "Status: Planiranje. Strategija za idući tjedan definiran."
        *   *Tehnika:* "Status: Čeka DNS propagaciju."

### 4. `valter sastanak` (Intervencija)
*   **Funkcija:** Inicira sinkroni sastanak Direktora i Uprave (Branimira).
*   **Učestalost:** Preporuka jednom dnevno. Branimir šalje jedan podsjetnik dnevno, ali ne očekuje odgovor ako direktor nije prisutan.
*   **Svrha:**
    *   Pregled financija i smjera.
    *   Izdavanje naredbi za zapošljavanje (`valter hire`).
    *   Ad-hoc upiti ("Daj mi izvještaj o plaćama" -> Branimir delegira Milki -> Milka dostavlja -> Branimir javlja Direktoru).

---

## III. PROTOKOL KOMUNIKACIJE (TXT DATOTEKE)

Komunikacija se odvija putem `.md` datoteka unutar `KOMUNIKACIJA` foldera.

### 3.1. Struktura Zapisa
Samo jedan aktivan fajl po kanalu (npr. `KANAL_UPRAVA.md`).
Arhiviranje se vrši **mjesečno** (npr. `ARHIVA/2025-12_LOG.md`). Svake noći se znanje kondenzira u memoriju agenta, a tekući fajl čisti.

Format:
```text
[TIMESTAMP] (Ime Agenta) (Titula): Poruka...
ERIS: 
```

### 3.2. Pravila Detekcije
1.  **Odgovor:** Smatra se da je korisnik odgovorio **SAMO AKO** iza `ERIS:` slijede više od **2 znaka** koja nisu whitespace.
2.  **Prazan hod:** Ako je poruka prazna (samo `ERIS:`), agent to ignorira.
3.  **Ping:** Agent piše novu poruku ("Nisi mi odgovorio") **samo ako** je prošlo više od 24h od zadnjeg upita, ili ako je stvar kritična. Inače šuti i čeka.

---

## IV. PROTOKOL ZAPOŠLJAVANJA (KADROVSKA)

Zapošljavanje se inicira na `valter sastanak`. Proces nije trenutačan.

### 4.1. Ljudski Zaposlenik
1.  Naredba: "Zaposli čovjeka X".
2.  Akcija: Kreira se `05_LJUDI/IME_PREZIME` i `DOSJE.yaml`.
3.  **Vrijeme čekanja (6 sati):** Sustav čeka da se ručno unesu podaci. Agent za tog čovjeka je neaktivan.

### 4.2. Virtualni Zaposlenik (Agent)
1.  Naredba: "Zaposli agenta X (npr. Pravnik)".
2.  Akcija: Kreira se `00_SUSTAV/AGENTI/PRAVNIK`.
3.  **Faza 1 (Prvih 6 sati):** Inicijalizacija strukture. Mirovanje.
4.  **Faza 2 (Drugih 6 sati):** Edukacija. Agent samostalno čita `99_ZNANJE`, zakone, povijest tvrtke i prikuplja alate.
5.  **Aktivacija:** Tek nakon 12h agent postaje operativan (Zeleno svjetlo na TUI).

---

## V. AUTONOMIJA I ZNANJE

### 5.1. Samostalno Učenje
Agenti ne smiju stati ako im fali alat.
*   **Scenarij:** Milka treba izračunati kamate, a nema formulu.
*   **Zabranjeno:** Pitati direktora "Kako se ovo računa?".
*   **Obavezno:**
    1.  Milka koristi AI (Brain) da sazna metodu.
    2.  Milka piše skriptu (Bash/Go) i sprema je u svoj `ALATI` folder.
    3.  Milka izvršava zadatak.

### 5.2. Dosjei (Ljudski Resursi)
Svaki čovjek ima `DOSJE.yaml` u svom root folderu.
Struktura mora biti "stablolika" (slično kao `dctx` output) kako bi agenti mogli lako parsirati vještine, povijest i ovlasti.

```yaml
DOSJE:
  Identitet:
    Ime: Eris
    Uloga: Direktor
  Vjestine: [Strategija, Programiranje]
  Povijest_Odnosa:
    - [12.12.2025] Izdano odobrenje za X
```

---

## VI. HIJERARHIJA (ZLATNO PRAVILO)

1.  **Direktor** priča samo s **Branimirom** (`KANAL_UPRAVA.md`).
2.  **Branimir** (Menadžer) delegira zadatke **Milki** (Financije), **Inženjeru** (Tehnika) itd.
3.  Ostali agenti mogu kontaktirati Direktora (`KANAL_FINANCIJE.md`) **samo** ako trebaju specifično odobrenje ili ako ih je Branimir tamo uputio, ali generalno sve ide preko Uprave.

---

**ODOBRIO:**
Drug Eris, Generalni Direktor
