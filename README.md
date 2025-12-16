Here is the complete, updated `README.md`:

```markdown
# SUSTAV V.A.L.T.E.R. v3.0

**(Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj)**

> **POGON:** TEJL - Tvornica Elektroničkih Jedinica i Logike
> **SEKTOR:** Kibernetika i Automatizacija
> **ARHITEKTURA:** Living Engine (Autonomna Simulacija)
> **VERZIJA:** 3.0.0
> **STATUS:** ŽIV

---

## 🧬 ŠTO JE V.A.L.T.E.R. v3.0?

VALTER više nije "chatbot" niti "alat" koji čeka vaše naredbe.
**VALTER je digitalni organizam.**

U verziji 3.0, sustav je prešao s *reaktivne* (čekam poruku) na *proaktivnu* (tražim posao) arhitekturu.

### Ključne promjene:
1.  **Energija (Action Points):** Sustav ima dnevni energetski budžet (default: 1000 AP). Svaka misao, čitanje datoteke ili pretraga interneta troši energiju. Kad energije nestane, sustav spava do sutra.
2.  **Otkucaj Srca (Game Loop):** Jezgra sustava se vrti u beskonačnoj petlji. Svakih 10 sekundi agenti dobivaju priliku za djelovanje.
3.  **Maslowljeva Piramida Robota:** Agenti donose odluke na temelju prioriteta:
    *   🔴 **HITNO:** Odgovori na direktnu poruku direktora.
    *   🔵 **DUŽNOST:** Obavi zadatke iz mape `TASK_LISTE`.
    *   🟢 **RAST:** Ako nemaš posla, samostalno istražuj, uči i optimiziraj sustav (dok ima energije).

---

## 🔑 PREDUVJETI ZA POGON

Da bi sustav funkcionirao (vidio, mislio i pamtio), **MORATE** definirati varijable okoline u vašem `.zshrc` ili `.bashrc`. Bez ovoga agenti su lobotomizirani.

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

Slijedite ove korake točno ovim redoslijedom.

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

### KORAK 3: Glavni Pogon (SIMULACIJA)
Ovo pokreće "Život". **Ovaj terminal držite otvorenim.**
Ovdje ćete vidjeti status agenata i potrošnju energije u realnom vremenu.
```bash
valter aktiviraj
```

---

## 🕹️ UPRAVLJAČKA KONZOLA

Dok simulacija (`aktiviraj`) radi u jednom prozoru, koristite **novi terminal** za interakciju:

| Komanda | Opis |
| :--- | :--- |
| `valter status` | Prikazuje preostalu energiju (AP) i broj aktivnih agenata. |
| `valter sastanak` | **Direktna intervencija.** Chat s Upravom (Drug Branimir). Koristite ovo za izdavanje novih strateških naredbi. |
| `valter zaposli "ULOGA"` | Ručno zapošljavanje novog agenta (npr. `valter zaposli KNJIGOVODA`). |
| `valter dokumentacija` | Pokreće lokalni web server s uputama i arhitekturom. |
| `valter test` | Dijagnostika sustava (provjera ključeva). |

---

## 🧠 KAKO RADITI S VALTEROM? (H-A-H PROTOKOL)

Više ne morate mikromanagirati agente.

1.  **Dajte cilj:** Putem `valter sastanak` recite Branimiru: *"Želim da napravimo web stranicu."*
2.  **Gledajte:** Branimir će (ako ima energije) kreirati zadatak u `TASK_LISTE`.
3.  **Proaktivnost:** Agent `DEV_FRONTEND` (ili tko je već zadužen) će uočiti zadatak u idućem ciklusu, početi ga rješavati, trošiti energiju i pisati kod.
4.  **Izvještaj:** Kad je gotovo, agent će vas obavijestiti.

Ako agenti potroše svu energiju (1000/1000 AP), stat će s radom. To je normalno. Odmorite se i vi.

---

## 📂 STRUKTURA SVIJETA

*   `00_SUSTAV/` - Sistemske datoteke.
    *   `CACHE/world_state.json` - Stanje simulacije i energije.
    *   `LOGOVI/` - Dnevnik rada.
    *   `AGENTI/` - Umovi i memorija svakog radnika.
*   `01_UPRAVA/` do `04_TEHNIKA/` - Radni prostori sektora.
*   `05_LJUDI/` - Vaš ured. Ovdje sustav ostavlja poruke za vas.

---

*© 2025 TEJL d.o.o. - Sva prava pridržana po Zakonu o samoupravnim digitalnim dobrima.*
```
