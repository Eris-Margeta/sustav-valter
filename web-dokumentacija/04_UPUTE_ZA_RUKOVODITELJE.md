# KORISNIČKI PRIRUČNIK ZA RUKOVODITELJE

**KAKO UPRAVLJATI SUSTAVOM V.A.L.T.E.R.**

---

## 1. INSTALACIJA

Sustav je dizajniran za Unix okruženja (Linux/macOS).

**Preduvjeti:**
*   Instaliran **Go** (verzija 1.25 ili novija).
*   Terminal (Bash/Zsh).

**Postupak:**
1.  Pozicionirajte se u korijen projekta.
2.  Pokrenite instalacijsku skriptu:
    ```bash
    chmod +x install.sh
    ./install.sh
    ```
3.  Provjerite instalaciju upisivanjem `valter` u terminal.

---

## 2. KOMANDNI MOST

### `valter pokreni "IME TVRTKE"`
**Inicijalizacija sustava (Genesis).**
*   Koristi se samo jednom, na početku rada.
*   Kreira strukturu direktorija (Uredi, Arhiva, Protokol, Znanje).
*   Generira `CONFIG.yaml` s podacima tvrtke.

### `valter aktiviraj`
**GLAVNI POGON (DAEMON).**
*   Ovu komandu pokrećete u zasebnom terminalu i ostavljate da radi trajno.
*   Pokreće **TUI (Grafičko sučelje)** s prikazom statusa agenata.
*   U pozadini vrti "Mozak" koji prati promjene na datotekama i upravlja agentima.
*   *Napomena:* Nemojte gasiti ovaj prozor dok želite da tvrtka radi.

### `valter sastanak`
**INTERVENCIJA / CHAT.**
*   Pokreće proceduru hitnog sastanka s Upravom (Drug Branimir).
*   Ovo je jedini način za sinkronu (chat) komunikaciju.
*   Koristi se za:
    *   Prvu registraciju direktora.
    *   Odobravanje zapošljavanja novih agenata (`valter hire`).
    *   Ad-hoc naređenja i provjeru stanja.

### `valter status`
**BRZI IZVJEŠTAJ.**
*   Ispisuje trenutno stanje sustava u terminal (tekstualno).
*   Koristite ovo ako želite provjeriti radi li daemon ispravno bez otvaranja grafičkog sučelja.

---

## 3. KAKO RADITI S VALTEROM? (H-A-H PROTOKOL)

Sustav V.A.L.T.E.R. ne služi za čavrljanje. Vi radite svoj posao, on radi svoj. Komunikacija se odvija putem datoteka.

### Primjer: Plaćanje računa
1.  **Ulaz:** Dobili ste račun na email. Kopirajte PDF (ili sliku) u mapu:
    `02_FINANCIJE/ULAZNI_RACUNI/`
2.  **Proces:** Agent za financije (Milka) - ako je sustav aktiviran - će uočiti novi fajl.
    *   Analizirat će sadržaj (OCR/Vision).
    *   Pripremiti nalog za plaćanje.
3.  **Izlaz:** Milka će kreirati datoteku u mapi `98_PROTOKOL/ZA_ODOBRENJE/`.
4.  **Akcija:** Vi pregledate nalog. Ako je ispravan, promijenite mu ekstenziju ili ga premjestite u mapu `ODOBRENO` (točna procedura ovisi o trenutnoj verziji protokola).

### Primjer: Komunikacija s Upravom
1.  Otvorite datoteku: `05_LJUDI/[VAŠE_IME]/KOMUNIKACIJA/KANAL_UPRAVA.md`.
2.  Pročitajte zadnju poruku od Branimira.
3.  Upišite svoj odgovor ili nalog na dno datoteke, iza oznake `ODGOVOR:`.
4.  Spremite datoteku (`CTRL+S`).
5.  Gledajte na Dashboardu (`valter aktiviraj`) kako Branimir prelazi u **PLAVO** (Radno stanje).
