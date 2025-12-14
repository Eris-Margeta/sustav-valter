# VIZIJA I STRATEGIJA RAZVOJA

**KLASA:** 000-01/25-MASTER
**OBJEKT:** Strateški plan razvoja digitalne radne snage
**VERZIJA:** 2.1.0

---

## I. SRŽ I IDENTITET

**VALTER** (Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj) nije chatbot, nije "asistent" i nije "alat".

**VALTER je digitalni COO (Chief Operating Officer).**
Njegova svrha je preuzeti upravljanje tvrtkom do te mjere da ljudski vlasnik mora samo donositi strateške odluke "Da/Ne" (Human-in-the-Loop), dok VALTER obavlja svu operativu, birokraciju, analitiku i komunikaciju.

**Ključna razlika:**
VALTER ne čeka da ga pitaš. On ima svoj raspored. On zna da je danas 15. u mjesecu i da treba platiti PDV. On zna da smo preopterećeni i da nam treba novi radnik.

---

## II. OPERATIVNA DOKTRINA: "MANUAL FIRST, AUTO LATER"

Razvoj sustava temelji se na principu postupne automatizacije putem datotečnog sustava (**TFS - TEJL File System**).

1.  **Faza 1 (Ruke):** Agenti koriste datoteke za komunikaciju. Korisnik kopira račun u mapu, agent ga obrađuje.
2.  **Faza 2 (Oči):** Agenti dobivaju pristup internetu (Google Search) da bi razumjeli svijet oko sebe (zakone, cijene).
3.  **Faza 3 (Um):** Agenti počinju pisati vlastiti softver za rješavanje problema.

---

## III. KONCEPT "SELF-TOOLING" (SAMOIZGRADNJA)

Ovo je temelj V.A.L.T.E.R. 2.0 filozofije.
Mi inženjeri ne programiramo svaku sitnicu (npr. porezne stope). **Agenti sami stvaraju svoje znanje i alate.**

### Ciklus Učenja:
1.  **Istraživanje:** Knjigovođa koristi `google_search` da pronađe aktualni zakon o porezu na dohodak.
2.  **Kodiranje:** Knjigovođa koristi `write_file` da napiše Python ili Bash skriptu koja implementira tu formulu.
    *   *Sigurnosna napomena:* Python skripte se vrte isključivo u izoliranim virtualnim okruženjima (VENV).
3.  **Verifikacija:** Knjigovođa testira skriptu.
4.  **Pohrana:** Skripta postaje trajni alat u mapi `ALATI/`, a procedura se zapisuje u `MEMORIJA/`.

**Rezultat:** Što dulje sustav radi, to je pametniji i bogatiji alatima koje su napisali sami agenti.

---

## IV. ORGANSKI RAST (ZAPOŠLJAVANJE)

Sustav nije statičan. On raste s poslovanjem.

**Proces:**
1.  **Detekcija:** Uprava (Branimir) primjećuje da se gomilaju neobrađeni mailovi u `INBOX`-u.
2.  **Prijedlog:** Branimir šalje dopis Direktoru: *"Druže, sektor Komunikacije je preopterećen (RPM > 90%). Predlažem zapošljavanje Agenta: TAJNICA."*
3.  **Odobrenje:** Direktor (Čovjek) odgovara: *"Odobravam."*
4.  **Zapošljavanje:** Sustav poziva `hire_agent`. Kreira se novi folder, novi dosje, novi kanal. "Tajnica" se budi, čita svoje upute i počinje raditi.

Ovo omogućuje da tvrtka krene s jednim agentom, a završi s digitalnim kolektivom od 50 specijalista, bez da inženjer mora napisati liniju Go koda.

---

## V. TEHNOLOŠKI STACK

*   **Jezgra:** Go (Golang) v1.25.
*   **Mozak:** Google Gemini (Native Grounding & Reasoning).
*   **Oči:** Google Custom Search API (Cacheirani rezultati).
*   **Memorija:** Datotečni sustav (Txt, Md, Yaml, JSON).
*   **Alati:** Bash, Python (v3.12, VENV), Go.

---

**CILJ PROJEKTA:** Stvoriti softver koji je toliko dobar, autonoman i "živ" da ćemo se jednog dana pitati radi li on za nas, ili mi za njega.

*Sretno, Druže.*
