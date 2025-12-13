Evo `README.md` datoteke. Dizajnirana je kao naslovna stranica tehničkog priručnika, spajajući estetiku projekta s jasnim, modernim uputama za korištenje.

Kopiraj ovaj sadržaj u korijen projekta.

***

# SUSTAV V.A.L.T.E.R.

**(Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj)**

> **RADNA ORGANIZACIJA:** TEJL - Sektor za Kibernetiku
> **VERZIJA JEZGRE:** 1.0.0-ALPHA
> **ARHITEKTURA:** GO (Golang) v1.25

---

## 📖 O SUSTAVU

**VALTER** nije običan "chatbot". To je **Digitalni Rukovoditelj** i operativni sustav za vašu tvrtku.

Za razliku od standardnih AI alata, VALTER "živi" u vašem datotečnom sustavu (**TFS - TEJL File System**). On ne zahtijeva bazu podataka; on koristi mape i tekstualne datoteke kako bi održavao stanje, pamtio odluke i upravljao poslovanjem (financije, razvoj, komunikacija) uz vojničku disciplinu i birokratsku preciznost karakterističnu za industrijske gigante 1980-ih.

---

## 🛠️ PROTOKOL INSTALACIJE

Sustav je dizajniran za **Unix/Mac** okruženje.

### 1. Preduvjeti
*   Instaliran **Go 1.25** ili noviji.
*   Pristup terminalu s administratorskim ovlastima (`sudo`).

### 2. Izgradnja i Instalacija
Koristite priloženu skriptu za automatsku kompilaciju i instalaciju u sistemsku putanju (`/usr/local/bin`).

```bash
chmod +x install.sh
./install.sh
```

Nakon uspješne instalacije, komanda `valter` bit će dostupna u cijelom sustavu.

---

## ⚙️ KONFIGURACIJA POGONA

Prije prvog pokretanja, potrebno je definirati varijable okoline (najbolje u vašem `.zshrc` ili `.bash_profile`):

```bash
# --- OBVEZNO: AI PROVIDERI (Jedan ili oba) ---
export GEMINI_API_KEY="vaš_google_ključ"
export OPENROUTER_API_KEY="vaš_openrouter_ključ"

# --- OPCIONALNO: FINO PODEŠAVANJE (Preporučeno) ---
# Odabir "mozga" (gemini ili openrouter)
export VALTER_PROVIDER="gemini"

# Odabir modela (Preporuka: gemini-1.5-flash radi stabilnosti i limita)
export VALTER_MODEL="gemini-1.5-flash"

# Requests Per Minute (Brzina rada)
# Sustav ima ugrađeni limiter. Preporuka je 2 RPM za siguran rad.
export VALTER_RPM="2"
```

---

## 🚀 OPERATIVNI RAD

### 1. Inicijalizacija Tvrtke (Genesis)
Pozicionirajte se u prazan direktorij gdje želite osnovati tvrtku i pokrenite:

```bash
valter init "IME VAŠE TVRTKE d.o.o."
```
Ovo će generirati **TFS** (strukturu mapa: `01_UPRAVA`, `02_FINANCIJE`...) i osnovne konfiguracijske datoteke.

### 2. Provjera Statusa
Za provjeru veza s centralnim komitetom (AI API) i učitanih postavki:

```bash
valter status
```

### 3. Konzultacije (Glavni Terminal)
Za razgovor s Drugom Rukovoditeljem i izdavanje naredbi:

```bash
valter consult
```

---

## 📂 REFERADA (DOKUMENTACIJA)

Za sve inženjere koji rade na razvoju i održavanju sustava VALTER, obavezno je proučavanje sljedeće dokumentacije koja se nalazi u ovom repozitoriju:

*   **[UPUTE-ZA-RAZVOJ.md](UPUTE-ZA-RAZVOJ.md)**
    *   *Sadržaj:* Filozofija koda, standardi imenovanja, arhitektura kernela, sigurnosni protokoli.
    
*   **[ZADATCI.md](ZADATCI.md)**
    *   *Sadržaj:* Strateški plan razvoja, trenutni prioriteti (TODO lista) i dugoročna vizija.

---

**SMRT BAGOVIMA - SLOBODA KODU!**
