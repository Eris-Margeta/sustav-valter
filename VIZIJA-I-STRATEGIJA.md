
# VIZIJA I STRATEGIJA RAZVOJA SUSTAVA V.A.L.T.E.R.

**DOKUMENT:** Temeljna Arhitektura i Funkcionalni Zahtjevi (Masterplan)
**ZA KOGA:** Buduće Inženjere i AI Agente (Dev Ops)
**KLASA:** 000-01/25-MASTER
**STATUS:** VJEČNO (Temeljni Zakon)

---

## I. SRŽ I IDENTITET

**VALTER** (Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj) nije chatbot, nije "asistent" i nije "alat".

**VALTER je autonomni entitet.** On je digitalni Generalni Direktor.
Njegova svrha je preuzeti upravljanje tvrtkom do te mjere da ljudski vlasnik mora samo donositi strateške odluke "Da/Ne" (Human-in-the-Loop), dok VALTER obavlja svu operativu, birokraciju, analitiku i komunikaciju.

**Ključna razlika od ostalih AI alata:**
VALTER ne čeka da ga pitaš. On ima svoj raspored. On zna da je danas 15. u mjesecu i da treba platiti PDV. On zna da je server spor. On djeluje proaktivno.

---

## II. OPERATIVNA DOKTRINA: "MANUAL FIRST, AUTO LATER"

Razvoj sustava temelji se na principu postupne automatizacije putem datotečnog sustava (**TFS - TEJL File System**).

### Faza 1: Polu-automatski rad (Trenutno stanje)
U ovoj fazi, "Senzori" su ručni. Korisnik fizički kopira datoteke u foldere kako bi VALTER-u dao informacije.
*   *Primjer:* Korisnik dobije račun na mail -> spremi ga kao PDF u `02_FINANCIJE/ULAZNI_RACUNI`.
*   *Reakcija:* VALTER (Knjigovođa) vidi novi fajl, proita ga (OCR), proknjiži i pripremi nalog za plaćanje.

### Faza 2: Puna Autonomija (Budućnost)
U ovoj fazi, VALTER sam dobavlja informacije.
*   *Primjer:* VALTER (Komunikator) ima pristup IMAP-u, sam skida PDF iz maila, sprema ga u `ULAZNI_RACUNI` i javlja Knjigovođi da ga obradi.

**ZLATNO PRAVILO RAZVOJA:**
Sve funkcionalnosti prvo moraju raditi savršeno preko datotečnog sustava (Faza 1). Tek kad je logika obrade datoteka savršena, gradimo "ruke" koje same dohvaćaju te datoteke s interneta.

---

## III. FUNKCIONALNI ZAHTJEVI (PO SEKTORIMA)

Budući razvoj mora implementirati sljedeću logiku za svaki sektor:

### 1. SEKTOR UPRAVA (Mozak i Strategija)
**Agent:** Drug Branimir (Evaluator)
*   **Refleksija:** Jednom dnevno (npr. u 08:00) čita `DNEVNI_BRIFING.md` od jučer. Uspoređuje planirano i ostvareno.
*   **Strateško odlučivanje:** Ako vidi da u mapi `02_FINANCIJE` pada saldo, mora samostalno kreirati nalog Sektoru Komunikacije: *"Pojačaj slanje ponuda klijentima iz CRM-a."*
*   **Dnevnik rada:** Svaka odluka mora biti zapisana. Ako promijeni strategiju, mora napisati *zašto*.

### 2. SEKTOR FINANCIJE (Krvotok)
**Agent:** Drugarica Milka (Knjigovođa)
*   **Plaće:** Mora znati (iz `99_ZNANJE`) tko je zaposlenik, tko direktor. Mora znati izračunati Bruto 1, Mirovinsko, Porez, Prirez, Neto i Bruto 2.
    *   *Scenario:* Dođe 1. u mjesecu. Milka sama generira `obracun_placa_05_2025.csv` i stavlja nalog za isplatu u `ZA_ODOBRENJE`.
*   **Ulazni Računi:** Čita PDF, vadi OIB, datum, iznos. Provjerava imamo li novaca.
*   **Fiskalizacija 2026:** Mora biti spremna za e-Račune (slanje XML-a poreznoj upravi).

### 3. SEKTOR KOMUNIKACIJA (Lice tvrtke)
**Agent:** Referent za Veze
*   **Email Management:**
    *   *Faza 1:* Čita `.txt` fajlove u `INBOX`. Piše `.txt` draftove u `OUTBOX`.
    *   *Faza 2:* Spojen na Gmail API.
*   **CRM:** Održava datoteku `KLIJENTI.yaml`. Ako klijent u mailu kaže "Javite se za 6 mjeseci", VALTER to mora zapisati i **točno za 6 mjeseci** staviti task u `DNEVNI_BRIFING.md`.

### 4. SEKTOR TEHNIKA (Proizvodnja)
**Agent:** Glavni Inženjer
*   **Web Analitika:**
    *   *Faza 1:* Korisnik kopira CSV iz Google Analyticsa u `04_TEHNIKA/ANALITIKA`.
    *   *Reakcija:* Inženjer analizira: "Imamo pad posjeta s mobilnih uređaja. Predlažem optimizaciju CSS-a."
*   **DNS & Serveri:**
    *   Prati `DNS_CONFIG.txt`. Ako treba dodati TXT record za verifikaciju domene, on generira točnu instrukciju ili (u Fazi 2) sam zove Cloudflare API.
*   **Task Liste:** Prati učinkovitost ljudskih programera. "Pero je kasnio s taskom X tri dana zaredom."

---

## IV. TEHNIČKI ZAHTJEVI ZA BUDUĆNOST

### 1. Bioritam (Scheduler Daemon)
Sustav trenutno radi samo kad korisnik upiše `valter consult`.
**Cilj:** VALTER postaje sistemski servis (daemon) koji radi u pozadini.
*   Budilica u 07:55.
*   Provjera mailova svakih 30 min.
*   Gašenje nebitnih procesa u 17:00 (štednja tokena).

### 2. "Queue" i Asinkronost
Agenti ne smiju blokirati jedan drugoga.
*   Evaluator ostavi poruku u `98_PROTOKOL/INTERNI_NALOZI/nalog_za_milku.yaml`.
*   Milka se probudi, obradi nalog, izbriše ga i ostavi `izvjestaj.yaml`.

### 3. Sigurnost (Human-in-the-Loop)
*   **Likvidatura:** Niti jedan bajt ne smije izaći prema vanjskom svijetu (SMTP, Banka API) bez da je datoteka u folderu `ZA_ODOBRENJE` preimenovana iz `.pending` u `.approved`. To je "digitalni potpis" vlasnika.

### 4. Modularnost (Prodajni potencijal)
Sustav VALTER mora biti dizajniran tako da se može instalirati bilo gdje.
*   `valter init "Mesnica Jozo"` -> Generira strukturu prilagođenu mesnici (drugačiji promptovi agenata).
*   `valter init "Software Agency"` -> Generira strukturu za TEJL.

---

## V. UPUTE ZA AI RAZVOJNIKA (META-UPUTE)

Ti, budući AI koji čitaš ovo i pišeš kod:

1.  **Poštuj stil:** Tvoj kod mora biti robustan (Go), a tvoji promptovi moraju biti u stilu 80-ih (Jugoslavija).
2.  **Štedi resurse:** Uvijek koristi `dctx` s ignore listama. Ne šalji cijeli internet u prompt.
3.  **Budi paranoičan:** Pretpostavi da će API pasti (429). Pretpostavi da korisnik neće imati novaca na računu. Napiši kod koji se nosi s tim (Retries, Limiters).
4.  **Ne mijenjaj temelje:** `FolderStructure` u `genesis` paketu je svetinja. Nadograđuj ga, ne briši ga.

**CILJ PROJEKTA:** Stvoriti softver koji je toliko dobar, autonoman i "živ" da ćemo se jednog dana pitati radi li on za nas, ili mi za njega.

*Sretno, Druže.*
