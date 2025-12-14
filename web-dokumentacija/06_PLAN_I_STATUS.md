# DNEVNIK RADOVA I PLAN RAZVOJA

**OBJEKT:** Repozitorij Izvornog Koda
**ODGOVORNA OSOBA:** Glavni Arhitekt
**STATUS PROJEKTA:** OPERATIVAN (FAZA 3: INTELIGENCIJA)
**VERZIJA SUSTAVA:** 2.1.0

---

## 🏗️ TRENUTNI STATUS

Sustav je uspješno tranzicirao u **Fazu 3 (Autonomija)**.
Agenti sada posjeduju "Oči" (Google Search), "Ruke" (Shell/Python) i sposobnost "Organskog Rasta" (Zapošljavanje).

### ✅ ZAVRŠENO (DONE)
*   [x] **Web Dokumentacija:** Uspostavljen centralni `localhost` arhiv znanja (`valter dokumentacija`).
*   [x] **Percepcija (Web Search):** Implementiran `Google Custom Search API` s lokalnim cacheiranjem rezultata.
*   [x] **Organski Rast (Hiring):**
    *   Kreiran `SystemCatalog` s definicijama uloga (DNK).
    *   Implementiran alat `hire_agent`.
    *   Branimir (Uprava) sada može, uz odobrenje, zaposliti nove agente.
*   [x] **Dinamički TUI:** Dashboard sada automatski detektira i prikazuje sve zaposlene agente u realnom vremenu.
*   [x] **Perzistencija (Checkpointing):** "Mozak" pamti stanje razmišljanja (`brain_state.json`) i nastavlja rad u slučaju prekida.
*   [x] **Crna Kutija (Logging):** Svi logovi se pišu na disk u realnom vremenu (`00_SUSTAV/LOGOVI/`).
*   [x] **Sigurnosni Protokoli:** Definirana stroga pravila za Python VENV i lokalne instalacije.

---

## 🔥 AKTIVNI RADNI NALOZI (TODO)

*   [ ] **Testiranje Autonomije:** Provesti "Stress Test" gdje Knjigovođa mora samostalno istražiti zakon i napisati Python skriptu za obračun plaće bez ljudske intervencije.
*   [ ] **Email Integracija (Faza 4):** Spajanje Tajnice na IMAP protokol za čitanje pošte.
*   [ ] **Mobilni Terminal:** Istraživanje mogućnosti spajanja Telegram bota kao sučelja za direktora.

---

## 📅 POVIJEST PROMJENA (CHANGELOG)

### [2.1.0] - 14.12.2025. - "DOBA INTELIGENCIJE"
*   **Web Search:** Integracija Google Custom Search API-ja.
*   **Hiring Modul:** Sustav može dinamički kreirati nove agente (`valter zaposli`).
*   **Brain V2:** Dodan *checkpointing* mehanizam za perzistenciju misli.
*   **Dokumentacija:** Migracija na `web-dokumentacija` i interni web server.
*   **TUI V2:** Dinamičko renderiranje agenata i fiksiranje layouta logova.

### [2.0.0-DAEMON] - 14.12.2025.
*   **Arhitektura:** Prijelaz na "Always-On" Daemon.
*   **H-A-H Protokol:** Asinkrona komunikacija datotekama.

### [1.0.0-ALPHA] - 13.12.2025.
*   Inicijalna Go implementacija i Genesis protokol.

---

## 🔮 VIZIJA 2026 (FAZA 4 & 5)

*   **Q1 2026 (Ekspanzija):** Agenti dobivaju vlastite email adrese (`knjigovodja@tejl.hr`).
*   **Q2 2026 (Glas):** Integracija TTS/STT (Text-to-Speech) za glasovne sastanke s Branimirom.
*   **Q3 2026 (Singularnost):** Valter samostalno zakupljuje servere i širi infrastrukturu (uz budžet koji mu odredimo).

---

**NAPOMENA ARHIVARA:**
*Sustav je stabilan. Preporučuje se redoviti backup mape `00_SUSTAV`.*
