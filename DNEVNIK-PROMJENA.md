# DNEVNIK PROMJENA SUSTAVA V.A.L.T.E.R.

**OBJEKT:** Repozitorij Izvornog Koda
**ODGOVORNA OSOBA:** Glavni Arhitekt
**FORMAT DATUMA:** DD.MM.YYYY.

Sve značajne promjene na projektu bit će evidentirane u ovom dokumentu.
Format se temelji na principima [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), prilagođen internim standardima TEJL-a.

---

## [1.0.0-ALPHA] - 13.12.2025.

### 🏭 USVOJENO / NOVI POGONI
*   **Jezgra (Kernel):** Uspostavljena osnovna arhitektura sustava u programskom jeziku Go (v1.25).
*   **Protokol Genesis:** Implementiran modul za automatsku inicijalizaciju tvrtke (`valter init`), koji kreira **TFS** (TEJL File System) strukturu mapa (`01_UPRAVA`, `02_FINANCIJE`...).
*   **Kognitivna Matrica:** Povezivanje s AI providerima (Google Gemini i OpenRouter) putem `internal/providers` paketa.
*   **Konzultacijski Terminal:** Omogućen interaktivni rad s Drugom Rukovoditeljem putem naredbe `valter consult`.
*   **Sustavna Konfiguracija:** Učitavanje postavki iz `CONFIG.yaml` i sistemskih varijabli okoline (`.zshrc`).
*   **Instalacijska Skripta:** Dodan `install.sh` za automatsku kompilaciju i postavljanje binarne datoteke.

### 🔧 MODIFIKACIJE / REVIZIJE
*   **Optimizacija Očiju (`tools.go`):** Značajno unaprijeđen algoritam za skeniranje datoteka. Sustav sada automatski detektira i ignorira binarne datoteke, `.git` mape i prevelike datoteke radi drastične uštede tokena.
*   **Konfiguracija:** Prebačeno upravljanje ključnim parametrima (`VALTER_MODEL`, `VALTER_PROVIDER`) isključivo na ENV varijable radi sigurnosti i lakše izmjene "u letu".
*   **Vizualni Identitet:** Implementiran `internal/style` paket za retro-futuristički ispis teksta (typewriter efekt, boje jantara i fosfora).

### 🛠️ REMONT / POPRAVCI
*   **Stabilizacija Veze (Rate Limiting):** Riješen problem `429 Quota Exceeded` implementacijom `RateLimiter` modula (Centralna Banka Tokena). Sustav sada inteligentno čeka u redu umjesto da se ruši pod opterećenjem.
*   **Smart Retry:** Dodana logika za automatski ponovni pokušaj slanja upita u slučaju preopterećenja AI providera.
*   **Higijena Konteksta:** Popravljen bug gdje je sustav sam sebi slao binarnu datoteku `valter`, što je uzrokovalo preopterećenje konteksta.

---

## [0.0.1-INIT] - 13.12.2025.
*   Inicijalno postavljanje `go mod` i strukture direktorija.
*   Definicija vizije i misije projekta.

---

**NAPOMENA ARHIVARA:**
*Starije verzije nisu evidentirane u digitalnom obliku.*
