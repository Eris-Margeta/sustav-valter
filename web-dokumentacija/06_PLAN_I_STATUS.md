# DNEVNIK RADOVA I PLAN RAZVOJA

**OBJEKT:** Repozitorij Izvornog Koda
**ODGOVORNA OSOBA:** Glavni Arhitekt
**STATUS PROJEKTA:** U TIJEKU (FAZA 2 -> FAZA 3)
**VERZIJA SUSTAVA:** 2.0.0-DAEMON

---

## 🏗️ TRENUTNI FOKUS (PRIORITETI)

Sustav se nalazi u tranziciji između **Faze 2 (Arhitektura)** i **Faze 3 (Inteligencija)**.
Trenutni prioritet je omogućiti agentima "oči" (pristup internetu) i "autonomiju učenja".

### 🔥 AKTIVNI RADNI NALOZI (TODO)
*   [x] **Konsolidacija Dokumentacije:** Izrada centralnog `web-dokumentacija` repozitorija i brisanje starih `.md` datoteka.
*   [ ] **Web Search Modul (Oči):**
    *   Implementacija `google_search` alata koristeći **Gemini Search Grounding** API.
    *   Omogućavanje agentima da dohvate stvarne podatke (zakone, cijene, vijesti).
*   [ ] **Autonomija Učenja (Mozak):**
    *   Izmjena sistemskih promptova: Agenti više ne traže hard-kodirane funkcije.
    *   Knjigovođa mora moći: (1) Pretražiti zakon, (2) Napisati bash skriptu za izračun, (3) Spremiti skriptu za buduću upotrebu.
*   [ ] **Detekcija Kadrova (HR):**
    *   Logika kojom Uprava (Branimir) detektira "usko grlo" i predlaže Rukovoditelju otvaranje novog radnog mjesta (Agenta).

---

## 🐛 POZNATI KVAROVI (BUG LISTA)

*   **[SREDNJE] Web Search Paraliza:** Agent trenutno halucinira da ima pristup internetu ili pokušava koristiti `curl` koji biva blokiran. (Rješenje: Implementacija Gemini Search alata).
*   **[NISKO] Sub-Agent Loop:** Ponekad agent zapne u petlji pokušavajući isti alat više puta ako dobije grešku. (Rješenje: Poboljšanje `retry` logike u `kernel/meeting.go`).

---

## 📅 POVIJEST PROMJENA (CHANGELOG)

### [2.0.0-DAEMON] - 14.12.2025.
*   **Arhitektura:** Potpuni prijelaz na "Always-On" Daemon arhitekturu.
*   **Dokumentacija:** Uspostavljen Centralni Web Arhiv (`web-dokumentacija/`). Definiran Brand Identity tvrtke TEJL.
*   **Strategija:** Redefinicija pristupa znanju. Umjesto hard-kodiranja matematike, agenti postaju **autonomni istraživači** koji sami grade svoje alate.
*   **Komunikacija:** Implementiran H-A-H protokol (Human-Agent-Hybrid) putem datoteka.

### [1.1.0-BETA] - 13.12.2025.
*   **Optika (DCTX):** Implementiran napredni modul za čitanje konteksta direktorija koji štedi tokene (diff analiza).
*   **Alati:** Dodana mogućnost `write_file` i `run_shell_command`. Agenti su dobili "ruke".
*   **Sub-Agenti:** Implementiran "Kolegij" (`sazovi_kolegij`) za rješavanje složenih problema.

### [1.0.0-ALPHA] - 13.12.2025.
*   **Kernel:** Inicijalna Go implementacija.
*   **Genesis:** Protokol za kreiranje strukture direktorija (`valter pokreni`).
*   **TUI:** Osnovno terminalsko sučelje.

---

## 🔮 BUDUĆNOST (ROADMAP)

### FAZA 4: EKSPANZIJA (Q1 2026)
*   **Email Integracija:** Agenti dobivaju pristup IMAP/SMTP protokolu.
*   **CRM Modul:** Automatsko praćenje klijenata u `YAML` bazi.
*   **Mobilni Pristup:** Mogućnost slanja naloga putem Telegram/Signal bota koji piše u `.md` datoteke.

### FAZA 5: SINGULARNOST (Q3 2026)
*   **Potpuna Autonomija:** Direktor samo odobrava financijske transakcije.
*   **Samoreplikacija:** Valter može instalirati svoju kopiju na novi server.

---

**NAPOMENA ARHIVARA:**
*Sve izmjene su provedene sukladno VIZIJI I STRATEGIJI (KLASA: 000-01/25-MASTER).*
