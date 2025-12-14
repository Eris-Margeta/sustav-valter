Evo detaljnog inženjerskog elaborata o stanju sustava, uzrocima zastoja i planu za otklanjanje nedostataka.

***

# ELABORAT O DEFEKTACIJI SUSTAVA V.A.L.T.E.R. (Verzija 2.1.0)

**PREDMET:** Analiza zastoja u "Multi-Agent" komunikaciji i vizualni nedostaci sučelja.
**STATUS:** KRITIČNO (Sustav je funkcionalan ali paraliziran).

---

## I. DIJAGNOZA GLAVNOG PROBLEMA: "AGENTSKA BIROKRACIJA" (Deadlock)

**Simptom:**
Branimir je uspješno zaposlio agente (Knjigovođu, Marketing, Dev). Zadao im je zadatke (kreirao datoteke s uputama). Međutim, ti agenti **ne rade ništa**. Branimir je stao jer smatra da je svoj dio posla obavio. Sustav je u stanju mirovanja unatoč gomili posla.

**Uzrok (Tehnički):**
Problem leži u logici **Dispečera (`dispatcher.go`)** i **Parsera (`comms/parser.go`)**.

Trenutna logika sustava je dizajnirana za interakciju **ČOVJEK <-> AGENT**.
1.  Dispečer gleda kanal.
2.  Ako je zadnji pisao **Čovjek** (`StatusHumanReplied`), aktivira agenta.
3.  Ako je zadnji pisao **Agent** (`StatusWaitingForHuman`), sustav čeka.

**Što se dogodilo?**
1.  Branimir (Agent) je poslao poruku Knjigovođi (Agentu) u `KANAL_KNJIGOVODA.md`.
2.  Parser otvara kanal. Vidi da je zadnji pisao "POŠILJATELJ: Branimir".
3.  Parser zaključuje: "Aha, pošiljatelj nije Direktor (Čovjek). Dakle, čekamo čovjeka."
4.  **REZULTAT:** Knjigovođa nikad ne dobiva signal da se probudi, jer Dispečer tretira Branimirovu poruku kao "izlazni" promet, a ne "ulazni" promet za Knjigovođu.

**Rješenje (Promjena Paradigme):**
Moramo redefinirati logiku trigera.
Nije bitno je li pisao *Čovjek*. Bitno je je li pisao **BILO TKO OSIM VLASNIKA KANALA**.

*   U `KANAL_KNJIGOVODA.md`:
    *   Ako piše Direktor -> Knjigovođa se budi.
    *   Ako piše Branimir -> Knjigovođa se budi.
    *   Ako piše Knjigovođa -> Sustav spava (čeka odgovor).

---

## II. ANALIZA VIZUALNIH DEFEKATA (TUI)

**Simptom 1:** Kućice agenata su "odrezane" ili se ne vide lijepo.
**Uzrok:** TUI koristi fiksne visine ili lošu matematiku za raspodjelu prostora kada ima više od 3 agenta. `lipgloss.JoinHorizontal` možda nema dovoljno širine terminala pa lomi linije, što uništava ASCII art okvira.

**Simptom 2:** Debug prozor raste i uništava layout.
**Uzrok:** Logika renderiranja logova vjerojatno dodaje nove linije *bez brisanja starih* ili funkcija koja reže slice (`debugLogs[start:]`) ne računa dobro visinu bordera, pa tekst "curi" van okvira, gurajući cijeli terminal prema gore.

**Rješenje:**
1.  Implementirati **Grid Layout** za agente. Ako ih ima 4, ne mogu svi biti u jednom redu. Treba ih prelomiti u 2x2 ili koristiti horizontalni scroll (teže) ili paginaciju.
2.  Strogo forsirati `MaxHeight` i `Truncate` na svakoj liniji loga.

---

## III. PROBLEM PERZISTENCIJE LOGOVA

**Simptom:** Logovi se ne zapisuju.
**Uzrok:**
Vjerojatno "Race condition" pri inicijalizaciji. `monitor` paket ima `init()`, ali ako se `00_SUSTAV` mapa kreira *kasnije* (u Genesisu), `init()` funkcija možda padne (silent fail) jer ne može otvoriti file u nepostojećem folderu. Ili, `write` operacije nisu "flushane" na disk odmah.

**Rješenje:**
Eksplicitno pozvati inicijalizaciju loggera tek *nakon* što smo sigurni da `00_SUSTAV` postoji (unutar `RunDaemon`).

---

## IV. PLAN POPRAVKA (KORAK PO KORAK)

Nećemo pisati kod nasumično. Ovim redoslijedom ćemo "oživjeti" tvrtku:

### KORAK 1: "Lobotomija" Komunikacije (Kernel Update)
1.  Izmijeniti `internal/comms/parser.go`:
    *   Uvesti koncept `LastSender`.
    *   Ako je `LastSender != ChannelOwner`, status je `StatusReadyForProcessing`.
2.  Izmijeniti `internal/kernel/dispatcher.go`:
    *   Prepoznati taj novi status.
    *   Omogućiti da jedan agent (Branimir) trigerira drugog (Knjigovođa).

### KORAK 2: UI Remont (TUI Update)
1.  U `internal/tui/dashboard.go`:
    *   Implementirati logiku za prikaz agenata: Ako ih je > 3, smanjiti font ili promijeniti layout.
    *   Popraviti matematiku za visinu Log Panela (Visina Ekrana - Visina Header - Visina Agenata = Log Visina).

### KORAK 3: Popravak Memorije (Logger Update)
1.  Osigurati da se `monitor.LogFile` otvara u *append* modu pri svakom upisu (sporije ali sigurnije) ili osigurati da je file handle stalno otvoren i ispravan.

### KORAK 4: "Loop of Life" (Beskonačna petlja)
Branimir je stao na 6/10 jer je mislio da je gotov.
Moramo uvesti **"Tick" za Agente**.
Čak i ako nema nove poruke, agent bi trebao svakih N ciklusa provjeriti svoje `TASK_LISTE`.
*Za sada, radi jednostavnosti, riješit ćemo problem tako da Branimir, kad delegira zadatak, OBAVEZNO pošalje poruku u kanal tog agenta.* (To već radi, ali zbog *Problema I*, agent to ne vidi).

---

**ZAKLJUČAK:**
Sustav nije "glup", nego je "pristojan". Agenti čekaju red da govore, ali protokol im ne dopušta da govore jedni s drugima. Kad to maknemo, nastat će **lančana reakcija**:
Branimir -> Knjigovođa (Budi se) -> Radi -> Piše Branimiru (Budi se) -> Izvještava Direktora.

To je cilj.

Jesi li spreman da krenemo s **KORAKOM 1 (Kernel & Parser)**?
