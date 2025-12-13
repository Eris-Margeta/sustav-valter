# STRATEŠKI PLAN RAZVOJA SUSTAVA V.A.L.T.E.R.
**Status:** Aktivno
**Prioritet:** Apsolutni

---

## 🛑 FAZA 1: PRIORITETNO (ODMAH)
*Cilj: Osigurati da VALTER može djelovati, a ne samo promatrati.*

- [ ] **Transfer "Ruku" (Tools Migration):**
    - Potrebno prebaciti `write_file_to_disk` i `run_shell_command` iz starog `eris-code` projekta u `internal/tools`.
    - Integrirati alate u `Brain` (funkcija `Think` mora slati definicije alata provideru).
    - Implementirati logiku izvršavanja (kada AI vrati `function_call`, mi ga moramo izvršiti i vratiti rezultat).

- [ ] **Vizualni Identitet (Rebranding):**
    - Ažurirati `printWelcome` u `main.go`. Umjesto generičkog teksta, mora ispisati veliki ASCII art "V.A.L.T.E.R." i puni akronim.
    - Uskladiti boje s estetikom 80-ih (Amber/Green terminal).

- [ ] **Agent: Knjigovođa (Drugarica Milka):**
    - Definirati novi sistemski prompt za financije.
    - Omogućiti pristup folderu `02_FINANCIJE`.
    - Implementirati alat `calculate_salary_hr` (Hardcoded Go funkcija za točan izračun plaća).

---

## ⚠️ FAZA 2: UPRAVO (Srednjoročno)
*Cilj: Povećanje autonomije i sigurnosti.*

- [ ] **Sustav "Likvidatura" (Human-in-the-Loop):**
    - Prije nego Valter pošalje mail ili napiše važan fajl, mora tražiti odobrenje.
    - Implementirati status `PENDING` za datoteke u `98_PROTOKOL/ZA_ODOBRENJE`.

- [ ] **Scheduler (Bioritam):**
    - Zamijeniti `consult` petlju sa sistemskim procesom (Daemon).
    - Implementirati "Jutarnji brifing" u 08:00 (automatsko skeniranje i report).

- [ ] **Memorija (Dugoročna):**
    - Implementirati čuvanje sažetaka razgovora u `00_SUSTAV/MEMORIJA`.
    - Sustav mora pamtiti odluke donesene prošli tjedan.

---

## 🔮 FAZA 3: KASNIJE (Dugoročno)
*Cilj: Potpuna dominacija na tržištu.*

- [ ] **Multi-Agent Orkestracija:**
    - Razdvojiti "Evaluatora" od "Izvršitelja". Evaluator samo piše naloge, Izvršitelji (drugi procesi) ih rješavaju.
- [ ] **Web Sučelje (Intranet):**
    - Jednostavan HTML dashboard koji prikazuje stanje iz `DNEVNI_BRIFING.md`.
- [ ] **PDF Manipulacija:**
    - Čitanje ulaznih računa (OCR) i automatsko knjiženje.

---

**NAPOMENA GLAVNOG ARHITEKTA:**
Trenutni fokus je isključivo na FAZI 1. Bez alata za pisanje (`write_file`), Valter je samo glorificirani *rea
