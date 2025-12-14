# VIZIJA I STRATEGIJA RAZVOJA

**KLASA:** 000-01/25-MASTER
**OBJEKT:** Strateški plan razvoja digitalne radne snage

---

## I. SRŽ I IDENTITET

**VALTER je autonomni entitet.** On je digitalni Generalni Direktor.
Njegova svrha je preuzeti upravljanje tvrtkom do te mjere da ljudski vlasnik mora samo donositi strateške odluke "Da/Ne" (Human-in-the-Loop), dok VALTER obavlja svu operativu, birokraciju, analitiku i komunikaciju.

**Ključna razlika od ostalih AI alata:**
VALTER ne čeka da ga pitaš. On ima svoj raspored. On zna da je danas 15. u mjesecu i da treba platiti PDV. On djeluje proaktivno.

---

## II. OPERATIVNA DOKTRINA: "MANUAL FIRST, AUTO LATER"

Razvoj sustava temelji se na principu postupne automatizacije putem datotečnog sustava (**TFS - TEJL File System**).

### Faza 1: Polu-automatski rad (Sadašnjost)
"Senzori" su ručni. Korisnik fizički kopira datoteke u foldere.
*   *Primjer:* Korisnik dobije račun na mail -> spremi ga kao PDF u `02_FINANCIJE/ULAZNI_RACUNI`.
*   *Reakcija:* VALTER vidi novi fajl, analizira ga i pripremi nalog.

### Faza 2: Puna Autonomija (Budućnost)
VALTER sam dobavlja informacije (IMAP, Web).

**ZLATNO PRAVILO:** Sve funkcionalnosti prvo moraju raditi savršeno preko datotečnog sustava. Tek kad je logika obrade datoteka savršena, gradimo "ruke" koje same dohvaćaju te datoteke.

---

## III. KONCEPT AUTONOMNOG UČENJA (NOVO)

Napuštamo ideju da inženjeri moraju programirati svaku sitnicu (npr. porezne stope).

**Novi pristup:**
Agenti su **autonomni stručnjaci**.
1.  **Direktor (Human)** zaposli Agenta (npr. Knjigovođu).
2.  **Knjigovođa** ne zna računati plaću u startu.
3.  **Knjigovođa** koristi **Google Search API** da pronađe "Zakon o radu RH 2025" i "Formula za izračun plaće".
4.  **Knjigovođa** sama piše svoje alate (Bash/Go skripte) unutar svog foldera kako bi automatizirala izračun.
5.  **Knjigovođa** sprema to znanje u `99_ZNANJE`.

Inženjeri grade **okvir za učenje** (mozak, pristup webu, pristup shellu), a ne **sadržaj znanja**.
