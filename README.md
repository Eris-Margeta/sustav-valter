# SUSTAV V.A.L.T.E.R.

**(Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj)**

> **RADNA ORGANIZACIJA:** TEJL - Sektor za Kibernetiku
> **VERZIJA JEZGRE:** 2.0.0-DAEMON
> **ARHITEKTURA:** GO (Golang) v1.25 + Bubbletea TUI

---

## 📖 O SUSTAVU

**VALTER** nije "chatbot". To je **Digitalni Organizam** koji živi u vašem datotečnom sustavu.

Za razliku od standardnih AI alata koji čekaju vaš upit, VALTER radi u pozadini (Daemon). On ima:
1.  **Bioritam:** Radi 0-24, prati vrijeme i rokove.
2.  **Hijerarhiju:** Direktor komunicira s Upravom (Drug Branimir), a Uprava delegira zadatke agentima (Milka, Inženjer).
3.  **Tijelo:** Vizualnu kontrolnu ploču (TUI) koja prikazuje stanje sustava u realnom vremenu.

Komunikacija se odvija **asinkrono** putem tekstualnih datoteka u mapi `05_LJUDI`. Nema chat prozora. Vi ostavljate nalog "na stolu", a Valter ga obrađuje kad stigne.

---

## 🛠️ PROTOKOL INSTALACIJE

Sustav je dizajniran za **Unix/Mac** okruženje.

### 1. Preduvjeti
*   Instaliran **Go 1.25** ili noviji.
*   Pristup terminalu.

### 2. Izgradnja i Instalacija
Koristite priloženu skriptu za automatsku kompilaciju i instalaciju.

```bash
chmod +x install.sh
./install.sh
```

---

## ⚙️ KONFIGURACIJA POGONA

Definirajte varijable okoline (u `.zshrc` ili `.bash_profile`):

```bash
# --- OBVEZNO ---
export GEMINI_API_KEY="vaš_ključ"

# --- PREPORUČENO (Zaštita od limita) ---
# Broj zahtjeva po minuti (Request Per Minute).
# Za Free Tier preporučuje se 5 do 10.
export VALTER_RPM="5"
```

---

## 🚀 OPERATIVNI RAD

### 1. Inicijalizacija (Genesis)
Ako pokrećete sustav prvi put u novom direktoriju:

```bash
valter pokreni "IME TVRTKE d.o.o."
```
Ovo kreira **TFS** (strukturu mapa: `01_UPRAVA`, `02_FINANCIJE`...).

### 2. Aktivacija Sustava (Daemon)
Ovo je glavna komanda. Ona pokreće "mozak" i grafičko sučelje. Držite ovaj terminal otvorenim.

```bash
valter aktiviraj
```
*Vidjet ćete status agenata (Zeleno/Žuto/Plavo) i logove aktivnosti.*

### 3. Inicijalni Sastanak / Intervencija
Za registraciju direktora ili hitne sastanke s upravom (sinkroni chat):

```bash
valter sastanak
```

### 4. Komunikacija (H-A-H Protokol)
Kada sustav radi (`aktiviraj`), komunikacija se odvija ovako:
1.  Otvorite datoteku `05_LJUDI/[VAŠE_IME]/KOMUNIKACIJA/KANAL_UPRAVA.md`.
2.  Pročitajte poruku od Branimira.
3.  Upišite odgovor iza `ODGOVOR (...):`.
4.  Spremite datoteku.
5.  Gledajte na Dashboardu kako Branimir prelazi u **PLAVO** (Rad).

---

## 📂 STRUKTURA SUSTAVA (TFS)

*   `00_SUSTAV/`: Memorija agenata, cache i konfiguracija.
*   `01_UPRAVA/`: Strateški dokumenti i odluke.
*   `02_FINANCIJE/`: Računi, plaće, porezi.
*   `05_LJUDI/`: Uredi ljudskih zaposlenika (ovdje se odvija komunikacija).
*   `99_ZNANJE/`: Zakoni, procedure i priručnici.

---

**SMRT BAGOVIMA - SLOBODA KODU!**
