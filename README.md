# SUSTAV V.A.L.T.E.R.

**(Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj)**

> **POGON:** TEJL - Tvornica Elektroničkih Jedinica i Logike
> **VERZIJA:** 2.1.0 (DAEMON + INTELLIGENCE)
> **STATUS:** U POGONU

---

## 🛑 STOJ! PRVO PROČITAJ OVO.

Ovo je korijen izvornog koda. Za detaljnu filozofiju, arhitekturu i knjigu standarda, posjetite Službeni Arhiv:

👉 **[OTVORI WEB DOKUMENTACIJU](./web-dokumentacija/README.md)**
*(Ili pokreni komandu: `valter dokumentacija`)*

---

## 🔑 PREDUVJETI ZA POGON (API KLJUČEVI)

Verzija 2.1.0 uvodi **Inteligenciju** (Gemini) i **Vid** (Google Search). Da bi sustav funkcionirao, **MORATE** definirati sljedeće varijable okoline:

### 1. Mozak (Google Gemini)
*   Dohvati na: [Google AI Studio](https://aistudio.google.com/)
    ```bash
    export GEMINI_API_KEY="vaš_gemini_ključ"
    ```

### 2. Oči (Google Custom Search) - **NOVO!**
Bez ovoga agenti su slijepi i ne mogu istraživati zakone ni tržište.
*   Kreiraj tražilicu na: [Programmable Search Engine](https://programmablesearchengine.google.com/) (Odaberi "Search the entire web").
*   Dohvati **Search Engine ID (CX)**.
*   Dohvati **API Key** (Custom Search JSON API).
    ```bash
    export VALTER_SEARCH_CX="vaš_cx_id"
    export VALTER_SEARCH_KEY="vaš_search_api_ključ"
    ```

---

## 🚀 LANSIRNA SEKVENCA (DEPLOYMENT PROTOCOL)

Slijedite ove korake točno ovim redoslijedom za pokretanje sustava.

### KORAK 1: Higijena i Priprema
Briše stare konfiguracije i dokumente koji su sada ugrađeni u sustav.
```bash
chmod +x scripts/cleanup_old_docs.sh
./scripts/cleanup_old_docs.sh
```

### KORAK 2: Izgradnja (Build)
Preuzima nove biblioteke i kompajlira binarni zapis.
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

### KORAK 4: Glavni Pogon (Daemon)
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
| `valter zaposli "ULOGA"` | **HR Modul.** Ručno zapošljavanje (npr. `valter zaposli "KNJIGOVODA"`). *Preporuka: Pustite da Branimir to radi.* |
| `valter status` | Brzi tekstualni ispis stanja sustava. |
| `valter dokumentacija` | Pokreće lokalni web server s uputama i arhitekturom. |

---

## 🧠 NOVE SPOSOBNOSTI (v2.1.0)

1.  **Organski Rast:** Sustav može sam predložiti zapošljavanje novih agenata (npr. Knjigovođa, Marketing).
2.  **Web Istraživanje:** Agenti koriste Google Search za provjeru zakona i cijena.
3.  **Self-Tooling:** Agenti samostalno pišu Python/Bash skripte za rješavanje problema (unutar sigurnog okruženja).
4.  **Perzistencija:** "Mozak" pamti tijek misli čak i ako se sustav ugasi.

---

*© 2025 TEJL d.o.o. - Sva prava pridržana po Zakonu o samoupravnim digitalnim dobrima.*
```Naravno. Ovo je finalna verzija `README.md` datoteke koja služi kao "Upravljačka ploča" za inženjere.

Sadrži sve nove protokole, ključeve za "oči" sustava i točnu sekvencu za pokretanje nove inteligencije.

**File:** `README.md`

```markdown
# SUSTAV V.A.L.T.E.R.

**(Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj)**

> **POGON:** TEJL - Tvornica Elektroničkih Jedinica i Logike
> **VERZIJA:** 2.1.0 (DAEMON + INTELLIGENCE)
> **STATUS:** U POGONU

---

## 🛑 STOJ! PRVO PROČITAJ OVO.

Ovo je korijen izvornog koda. Za detaljnu filozofiju, arhitekturu i knjigu standarda, posjetite Službeni Arhiv:

👉 **[OTVORI WEB DOKUMENTACIJU](./web-dokumentacija/README.md)**
*(Ili pokreni komandu: `valter dokumentacija`)*

---

## 🔑 PREDUVJETI ZA POGON (API KLJUČEVI)

Verzija 2.1.0 uvodi **Inteligenciju** (Gemini) i **Vid** (Google Search). Da bi sustav funkcionirao, **MORATE** definirati sljedeće varijable okoline:

### 1. Mozak (Google Gemini)
*   Dohvati na: [Google AI Studio](https://aistudio.google.com/)
    ```bash
    export GEMINI_API_KEY="vaš_gemini_ključ"
    ```

### 2. Oči (Google Custom Search) - **NOVO!**
Bez ovoga agenti su slijepi i ne mogu istraživati zakone ni tržište.
*   Kreiraj tražilicu na: [Programmable Search Engine](https://programmablesearchengine.google.com/) (Odaberi "Search the entire web").
*   Dohvati **Search Engine ID (CX)**.
*   Dohvati **API Key** (Custom Search JSON API).
    ```bash
    export VALTER_SEARCH_CX="vaš_cx_id"
    export VALTER_SEARCH_KEY="vaš_search_api_ključ"
    ```

---

## 🚀 LANSIRNA SEKVENCA (DEPLOYMENT PROTOCOL)

Slijedite ove korake točno ovim redoslijedom za pokretanje sustava.

### KORAK 1: Higijena i Priprema
Briše stare konfiguracije i dokumente koji su sada ugrađeni u sustav.
```bash
chmod +x scripts/cleanup_old_docs.sh
./scripts/cleanup_old_docs.sh
```

### KORAK 2: Izgradnja (Build)
Preuzima nove biblioteke i kompajlira binarni zapis.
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

### KORAK 4: Glavni Pogon (Daemon)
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
| `valter zaposli "ULOGA"` | **HR Modul.** Ručno zapošljavanje (npr. `valter zaposli "KNJIGOVODA"`). *Preporuka: Pustite da Branimir to radi.* |
| `valter status` | Brzi tekstualni ispis stanja sustava. |
| `valter dokumentacija` | Pokreće lokalni web server s uputama i arhitekturom. |

---

## 🧠 NOVE SPOSOBNOSTI (v2.1.0)

1.  **Organski Rast:** Sustav može sam predložiti zapošljavanje novih agenata (npr. Knjigovođa, Marketing).
2.  **Web Istraživanje:** Agenti koriste Google Search za provjeru zakona i cijena.
3.  **Self-Tooling:** Agenti samostalno pišu Python/Bash skripte za rješavanje problema (unutar sigurnog okruženja).
4.  **Perzistencija:** "Mozak" pamti tijek misli čak i ako se sustav ugasi.

---

*© 2025 TEJL d.o.o. - Sva prava pridržana po Zakonu o samoupravnim digitalnim dobrima.*
