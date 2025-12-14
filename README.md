# SUSTAV V.A.L.T.E.R.

**(Višenamjenski Automatizirani Logističko-Tehnološki Elektronički Rukovoditelj)**

> **POGON:** TEJL - Tvornica Elektroničkih Jedinica i Logike
> **VERZIJA:** 2.1.0
> **STATUS:** U POGONU

---

## 🛑 STOJ!

Ovo je korijen izvornog koda. Za detaljne upute i strateške planove posjetite Službeni Arhiv.

👉 **[OTVORI WEB DOKUMENTACIJU](./web-dokumentacija/README.md)**

---

## ⚡ CENTAR ZA KOMANDE

### 1. Inicijalizacija
```bash
valter pokreni "IME TVRTKE d.o.o."
```
*Kreira strukturu tvrtke (TFS) i postavlja konfiguraciju. Pokreće se samo jednom.*

### 2. Glavni Pogon (Daemon)
```bash
valter aktiviraj
```
*Pokreće TUI (Grafičko sučelje) i "mozak" sustava. Držite ovaj prozor otvorenim.*

### 3. Intervencija (Sastanak)
```bash
valter sastanak
```
*Pokreće chat s Upravom za izdavanje naredbi i strateške dogovore.*

### 4. Brzi Status
```bash
valter status
```
*Ispisuje trenutno stanje sustava u terminal (tekstualno).*

### 5. Arhiv Znanja (NOVO)
```bash
valter dokumentacija
```
*Pokreće lokalni web server (http://localhost:8080) i prikazuje kompletnu dokumentaciju kao internu web stranicu.*

---

## 🛠️ INSTALACIJA (ZA INŽENJERE)

```bash
chmod +x install.sh
./install.sh
```

---

*© 2025 TEJL d.o.o. - Sva prava pridržana po Zakonu o samoupravnim digitalnim dobrima.*
