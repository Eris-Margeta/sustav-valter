# SUSTAV V.A.L.T.E.R.

**(Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj)**

> **POGON:** TEJL - Tvornica Elektroničkih Jedinica i Logike
> **SEKTOR:** Kibernetika i Automatizacija
> **VERZIJA JEZGRE:** 2.1.0 (DAEMON + INTELLIGENCE)
> **STATUS:** U POGONU

---

## 📖 O SUSTAVU

**VALTER** nije "chatbot". To je **Digitalni Organizam** koji živi u vašem datotečnom sustavu.

Za razliku od standardnih AI alata, VALTER radi u pozadini (Daemon). On ima:
1.  **Bioritam:** Radi 0-24, prati vrijeme i rokove.
2.  **Hijerarhiju:** Direktor komunicira s Upravom (Drug Branimir), a Uprava samostalno zapošljava i delegira zadatke radnicima (Knjigovođa, Marketing...).
3.  **Tijelo:** Vizualnu kontrolnu ploču (TUI) koja prikazuje stanje sustava u realnom vremenu.
4.  **Autonomiju:** Agenti sami istražuju zakone (Google Search) i pišu vlastite alate (Python skripte).

---

## 🗂 SLUŽBENI ARHIV ZNANJA

Za dubinsko razumijevanje filozofije i arhitekture, konzultirajte dokumentaciju u mapi `web-dokumentacija/` ili pokrenite `valter dokumentacija`.

*   **[VIZIJA I MISIJA](./web-dokumentacija/01_VIZIJA_I_MISIJA.md)** - Doktrina autonomije i "Self-Tooling".
*   **[ARHITEKTURA SUSTAVA](./web-dokumentacija/02_ARHITEKTURA_SUSTAVA.md)** - Hijerarhija, katalog radnih mjesta i kognitivna petlja.
*   **[TEHNIČKI PRIRUČNIK](./web-dokumentacija/03_TEHNICKI_PRIRUCNIK.md)** - Upute za developere, sigurnosni protokoli (VENV) i Search API.
*   **[UPUTE ZA RUKOVODITELJE](./web-dokumentacija/04_UPUTE_ZA_RUKOVODITELJE.md)** - Kako koristiti H-A-H komunikacijski protokol.
*   **[KNJIGA STANDARDA](./web-dokumentacija/05_KNJIGA_STANDARDA.md)** - Vizualni identitet i ton komunikacije (TEJL Brand).
*   **[PLAN I STATUS](./web-dokumentacija/06_PLAN_I_STATUS.md)** - Dnevnik promjena i roadmap.

---

## 🔑 PREDUVJETI ZA POGON (API KLJUČEVI)

Da bi sustav funkcionirao (vidio, mislio i pamtio), **MORATE** definirati varijable okoline u vašem `.zshrc` ili `.bashrc`:

### 1. Mozak (Google Gemini)
*   Izvor: [Google AI Studio](https://aistudio.google.com/)
    ```bash
    export GEMINI_API_KEY="vaš_gemini_ključ"
    ```

### 2. Oči (Google Custom Search)
Bez ovoga agenti su slijepi i ne mogu istraživati zakone ni tržište.
*   Izvor: [Programmable Search Engine](https://programmablesearchengine.google.com/) (Odaberi "Search the entire web").
    ```bash
    export VALTER_SEARCH_CX="vaš_cx_id"
    export VALTER_SEARCH_KEY="vaš_search_api_ključ"
    ```

---

## 🚀 PROTOKOL LANSIRANJA (DEPLOYMENT)

Slijedite ove korake točno ovim redoslijedom za pokretanje sustava.

### KORAK 1: Higijena
Briše stare konfiguracije i dokumente koji su sada ugrađeni u sustav.
```bash
chmod +x scripts/cleanup_old_docs.sh
./scripts/cleanup_old_docs.sh
```

### KORAK 2: Izgradnja (Build)
Preuzima biblioteke i kompajlira binarni zapis.
```bash
go mod tidy
chmod +x install.sh
./install.sh
```

### KORAK 3: Inicijalizacija (Samo prvi put)
Kreira strukturu tvrtke (TFS).
```bash
valter pokreni "TEJL d.o.o."
```

### KORAK 4: Dijagnostika (Obavezno)
Provjerava jesu li ključevi ispravni i dostupni.
```bash
valter test
```

### KORAK 5: Glavni Pogon (Daemon)
Pokreće TUI sučelje i kognitivnu petlju. **Ovaj terminal držite otvorenim.**
```bash
valter aktiviraj
```

---

## 🕹️ UPRAVLJAČKA KONZOLA

Kada je Daemon (`aktiviraj`) pokrenut, koristite **novi terminal** za izdavanje naredbi:

| Komanda | Opis |
| :--- | :--- |
| `valter sastanak` | **Glavni alat.** Chat s Upravom. Ovdje izdajete naredbe ("Trebam analizu..."). |
| `valter zaposli "ULOGA"` | **HR Modul.** Ručno zapošljavanje. *Preporuka: Pustite da Branimir to radi.* |
| `valter status` | Brzi tekstualni ispis stanja sustava. |
| `valter dokumentacija` | Pokreće lokalni web server s uputama i arhitekturom. |
| `valter test` | Provjera konekcije s Google servisima. |

---

## 🧠 NOVE SPOSOBNOSTI (v2.1.0)

1.  **Organski Rast:** Sustav sam predlaže zapošljavanje novih agenata (npr. "Trebamo Knjigovođu").
2.  **Web Istraživanje:** Agenti koriste Google Search za provjeru točnosti informacija.
3.  **Self-Tooling:** Agenti samostalno pišu Python/Bash skripte za rješavanje problema (unutar sigurnog VENV okruženja).
4.  **Perzistencija:** "Mozak" pamti tijek misli čak i ako se sustav ugasi (Checkpointing).
5.  **Multi-Agent Dispatcher:** Kernel paralelno obrađuje poruke više agenata.

---

*© 2025 TEJL d.o.o. - Sva prava pridržana po Zakonu o samoupravnim digitalnim dobrima.*
