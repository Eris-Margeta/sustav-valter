Evo detaljnog inženjerskog elaborata koji analizira rezultate prvog "živog" ciklusa.

Situacija je jasna: **Sustav ima veliku volju (energiju), ali mu fali disciplina i organizacija.** Agenti se ponašaju kao entuzijastični pripravnici koji trče po uredu, uzimaju tuđe papire i rade stvari napola.

Ovaj dokument je temelj za **Verziju 3.1**.

***

[DIRCONTXT_LLM_SNAPSHOT_V1]

<FILE_CONTENT_START ID="NEW_ELABORAT_OPTIMIZACIJA" PATH="ELABORAT-O-POBOLJSANJU-SUSTAVA.md">
# ELABORAT O POBOLJŠANJU SUSTAVA: "DISCIPLINA I STRUKTURA"

**PREDMET:** Analiza operativnog ciklusa "Genesis" (Prvih 1000 AP)
**STATUS:** KRITIČNA ANALIZA / PLAN POPRAVKA
**VERZIJA JEZGRE:** Priprema za v3.1

---

## 1. SAŽETAK ZATEČENOG STANJA

Nakon potrošenih 1000 energetskih jedinica, sustav je pokazao visoku razinu autonomije, ali nisku razinu operativne učinkovitosti.

### ✅ POZITIVNO (Što radi):
1.  **Hiring Mehanizam:** Branimir je uspješno prepoznao potrebu i zaposlio relevantne agente (Marketing, Frontend, Backend, Knjigovođa).
2.  **Marketing Sektor:** Agent `DIREKTOR_MARKETINGA` je odradio odličan posao. Izvještaji (`STRATEGIJA_KLIJENATA_IZVJESTAJ.md`) su detaljni, strukturirani i korisni.
3.  **Frontend Kodiranje:** Agent `DEV_FRONTEND` je generirao sintaktički ispravan React kod (`Header.js`, `Footer.js`).

### ❌ KRITIČNI DEFEKTI (Što ne radi):

#### A. "Sindrom Tuđeg Posla" (Cross-Contamination)
**Simptom:** U logovima vidimo da **Glavni Knjigovođa** radi na zadatku `FRONTEND_INSTALACIJA_OVISNOSTI.md`, a **Senior Backend Developer** radi na `WEB_STRANICA.md`.
**Uzrok:** Funkcija `checkTasks` u `agents/autonomy.go` je "slijepa". Ona skenira mapu `TASK_LISTE` i uzima *prvi* zadatak koji nije gotov, bez obzira na to kome je namijenjen.
**Posljedica:** Knjigovođa pokušava instalirati `npm` pakete (i vjerojatno ne uspijeva ili troši energiju uzalud), dok Frontend developer čeka red.

#### B. "Cargo Cult" Programiranje (Nedostatak Infrastrukture)
**Simptom:** Imamo `App.js` i `components/`, ali **NEMAMO** `package.json` niti `public/index.html`.
**Uzrok:** Agent je počeo pisati kod (završne detalje) prije nego je uspostavio temelje. Logovi pokazuju `npm install` koji je auditao "1 package" (vjerojatno ništa), jer `package.json` nije kreiran.
**Posljedica:** Web stranica se ne može pokrenuti. To je samo hrpa teksta, a ne aplikacija.

#### C. Onečišćenje Task Lista (File Spam)
**Simptom:** Mapa `04_TEHNIKA/TASK_LISTE` sadrži 21 datoteku! Tu su pomiješani *Planovi*, *Zadaci*, *Izvještaji o izvršenju* i *Statusi*.
**Uzrok:** Agenti kreiraju nove datoteke za svaki korak razmišljanja umjesto da ažuriraju jednu datoteku zadatka.
**Posljedica:** Sustav se guši u birokraciji. Agenti ne znaju što je aktualno.

---

## 2. TEHNIČKA RJEŠENJA (PLAN POPRAVKA v3.1)

Moramo implementirati strožu logiku "Tko, Što, Gdje".

### RJEŠENJE 1: Usmjeravanje Zadataka (Task Routing)

Moramo promijeniti način na koji agenti biraju zadatke.
**Trenutno:** `checkTasks` -> Daj mi bilo što iz `TASK_LISTE`.
**Novo:** `checkTasks` -> Daj mi zadatak koji u imenu sadrži MOJU ULOGU ili je u mom podfolderu.

**Implementacija:**
Branimir mora imenovati zadatke prefiksom:
*   `ZADATAK_DEV_FRONTEND_IzradaWebe.md`
*   `ZADATAK_KNJIGOVODA_Obracun.md`

Agent `DEV_FRONTEND` će ignorirati sve fajlove koji ne sadrže `DEV_FRONTEND` ili `FRONTEND`.

### RJEŠENJE 2: Tehnički Lead / Arhitekt (Sistemski Prompt)

Developeri (Frontend/Backend) moraju imati stroži prompt.
Moramo im ugraditi "Checklistu" prije pisanja koda:
1.  Postoji li `package.json`? Ako ne -> `npm init -y`.
2.  Postoji li `index.html`?
3.  Jesu li instalirani paketi?

**Novi alat:** `check_file_exists(path)` (ili neka koriste `run_shell` sa `ls`).

### RJEŠENJE 3: Hijerarhija Mapa Zadataka

Umjesto jedne `TASK_LISTE` mape, svaka `TASK_LISTE` mora imati podfoldere:
*   `04_TEHNIKA/TASK_LISTE/INBOX/` (Novi zadaci)
*   `04_TEHNIKA/TASK_LISTE/WIP/` (U izradi)
*   `04_TEHNIKA/TASK_LISTE/DONE/` (Arhiva)

Kada agent uzme zadatak, mora ga premjestiti (`mv`) iz `INBOX` u `WIP`. Tako dva agenta neće uzeti isti zadatak.

---

## 3. PLAN AKCIJE (KODIRANJE)

Ovo su datoteke koje ćemo mijenjati u idućem koraku:

1.  **`internal/agents/autonomy.go`**:
    *   Ažurirati `checkTasks` funkciju da filtrira po `RoleID` ili `RoleName`.
    *   Dodati logiku da agent "zaključa" zadatak (npr. preimenuje ga u `..._WIP.md` ili upiše svoje ime u njega).

2.  **`internal/agents/prompts.go`**:
    *   Ažurirati `UniversalSystemPrompt` s instrukcijom o "File Hygiene" (ne stvaraj smeće, briši nepotrebno).
    *   Dodati specifične instrukcije za `DEV` agente: "Prvo infrastruktura, onda kod."

3.  **`internal/tools/tools.go`**:
    *   Dodati alat za premještanje datoteka (`MoveFile`) kako bi agenti mogli organizirati taskove.

---

## 4. DUGOROČNA VIZIJA: "QA AGENT"

U budućnosti (v3.2), trebat ćemo agenta `QA_VODITELJ`.
Njegov jedini posao bit će:
1.  Ući u folder `04_TEHNIKA/DEV/frontend`.
2.  Pokrenuti `npm start` ili `npm build`.
3.  Ako ne radi, otvoriti "Bug Ticket" za Frontend Developera.

Ali za sada, **RJEŠENJE 1 (Routing)** je prioritet da spriječimo Knjigovođu da se bavi Reactom.

*Pripremio: Arhitekt Sustava*
</FILE_CONTENT_START ID="NEW_ELABORAT_OPTIMIZACIJA">

Slažeš li se s ovim planom?
Ključno je popraviti `autonomy.go` da Knjigovođa ne dira frontend taskove.

Ako si spreman, napisat ću ti **popravljeni `internal/agents/autonomy.go`**.
