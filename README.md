# SUSTAV V.A.L.T.E.R. v4.0 [DEPRECATED]

**(Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj)**

> **POGON:** TEJL - Tvornica Elektroničkih Jedinica i Logike
> **SEKTOR:** Kibernetika i Automatizacija
> **ARHITEKTURA:** Living Engine + Orchestration Matrix
> **VERZIJA:** 4.0.0 (Command Center Update)
> **STATUS:** ŽIV I DISCIPLINIRAN

---

## 🧬 ŠTO JE V.A.L.T.E.R.?

VALTER je **digitalni operativni centar**.
U verziji 4.0, sustav je evoluirao iz "autonomne simulacije" u **orkestrirani pogon**. Agenti više ne rade kaotično; oni slijede stroge operativne faze, poštuju hijerarhiju i koriste napredne alate za suradnju.

### Ključne inovacije v4.0:
1.  **Komandni Most (TUI):** Potpuno novo interaktivno sučelje s tabovima. Više ne morate uređivati tekstualne datoteke da biste razgovarali s agentima.
2.  **Orkestracija Faza:** Sustav radi u ciklusima: **PLANIRANJE** -> **IZVEDBA** -> **REVIZIJA**. Agenti spavaju ako nije njihova faza (npr. Frontend Dev ne dira kod dok Arhitekt planira).
3.  **Zaključavanje Resursa:** Dva agenta više ne mogu istovremeno uređivati isti fajl. Uveden je `lock_file` mehanizam.
4.  **Ekonomija Energije:** Svaka akcija (misao, pretraga, pisanje) troši AP (Action Points). Kad budžet presuši, pogon staje do sutra.

---

## 🔑 PREDUVJETI ZA POGON

Da bi sustav funkcionirao (vidio, mislio i pamtio), **MORATE** definirati varijable okoline u vašem `.zshrc` ili `.bashrc`.

### 1. Mozak (Google Gemini)
*   Izvor: [Google AI Studio](https://aistudio.google.com/)
    ```bash
    export GEMINI_API_KEY="vaš_gemini_ključ"
    ```

### 2. Oči (Google Custom Search)
Bez ovoga agenti ne mogu samostalno istraživati zakone ni tržište.
*   Izvor: [Programmable Search Engine](https://programmablesearchengine.google.com/) (Odaberi "Search the entire web").
    ```bash
    export VALTER_SEARCH_CX="vaš_cx_id"
    export VALTER_SEARCH_KEY="vaš_search_api_ključ"
    ```

---

## 🚀 PROTOKOL LANSIRANJA

### KORAK 1: Instalacija
Kompajlira binarni zapis i sprema ga u sistemsku putanju.
```bash
chmod +x install.sh
./install.sh
```

### KORAK 2: Inicijalizacija (Samo prvi put)
Kreira strukturu tvrtke (TFS), mape i konfiguraciju.
```bash
valter pokreni "TEJL d.o.o."
```

### KORAK 3: Bootstrap (Zapošljavanje Arhitekta)
Budući da sustav kreće u fazi **PLANIRANJA**, morate zaposliti nekoga tko smije raditi u toj fazi (inače će sustav stajati).
```bash
valter zaposli DEV_ARCHITECT
```

### KORAK 4: Glavni Pogon (KOMANDNI MOST)
Ovo pokreće interaktivno sučelje.
```bash
valter aktiviraj
```

---

## 🕹️ KORIŠTENJE KOMANDNOG MOSTA (TUI)

Novo sučelje se kontrolira tipkovnicom. Miš nije potreban.

### Navigacija
*   `F1` - **NADZOR (Overwatch):** Pregled statusa agenata, energije i sistemskih logova.
*   `F2` - **KOMUNIKACIJA (Comm-Link):** Direktni chat s agentima.
*   `F3` - **IZVJEŠĆA (Intel):** Preglednik generiranih dokumenata i zadataka.
*   `TAB` - Kruženje kroz tabove.
*   `CTRL+C` - Gašenje sustava.

### Tab F2: Komunikacija
Ovo je glavna konzola za izdavanje naredbi.
1.  Koristite `UP` i `DOWN` strelice za odabir agenta s lijeve strane (npr. `BRANIMIR` ili `DEV_ARCHITECT`).
2.  Desni prozor prikazuje povijest razgovora.
3.  Upišite naredbu u donje polje i pritisnite `ENTER`.

**Primjer naredbe:**
> *"Druže Arhitekte, kreiraj plan za izradu web stranice u Reactu."*

### Tab F3: Izvješća
Ovdje možete čitati dokumente koje su agenti stvorili bez izlaska u terminal.
1.  Odaberite datoteku strelicama.
2.  Pritisnite `ENTER` za prikaz sadržaja.
3.  Pritisnite `ESC` za povratak na listu.

---

## ⚙️ MEHANIKA SUSTAVA (ISPOD HAUBE)

### 1. Faze Rada
Sustav automatski upravlja tranzicijom, ali dobro je znati pravila:
*   **PLANIRANJE:** Rade samo `BRANIMIR`, `MARKETING_DIREKTOR` i `DEV_ARCHITECT`. Cilj: Napuniti mapu `TASK_LISTE`.
*   **IZVEDBA:** Rade svi "šljakeri" (`DEV_BACKEND`, `DEV_FRONTEND`, `KNJIGOVODA`). Prije rada moraju zaključati datoteku (`lock_file`).
*   **REVIZIJA:** Radi `QA_ENGINEER`. Provjerava kvalitetu prije zatvaranja ciklusa.

### 2. Hijerarhija Datoteka
*   `00_SUSTAV/` - Mozak, Logovi, Stanje svijeta.
*   `01_UPRAVA/` - Sektor za direktore i HR.
*   `04_TEHNIKA/` - Sektor za kod (Dev Team).
*   `05_LJUDI/` - Vaš ured.

---

## 📜 STARE (CLI) KOMANDE

Iako je TUI (`valter aktiviraj`) sada glavni način rada, stare komande i dalje rade:

| Komanda | Opis |
| :--- | :--- |
| `valter status` | Brzi tekstualni ispis stanja (Energija, Faza, Lockovi). |
| `valter zaposli "ULOGA"` | Ručno zapošljavanje (npr. `PRODAJA`, `QA_ENGINEER`). |
| `valter sastanak` | Legacy chat mod (koristite F2 u TUI umjesto ovoga). |
| `valter dokumentacija` | Pokreće lokalni web server s uputama. |
| `valter test` | Dijagnostika API ključeva. |

---

*© 2025 TEJL d.o.o. - Smrt fašizmu, sloboda narodu.*
