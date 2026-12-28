<p align="center">
  <img src="per-il-sito/elenco-file-icona-256.png" alt="Icona di Elenco File" width="112">
</p>

<h1 align="center">Elenco File</h1>

<p align="center"><b>Italiano</b> | <a href="README.en.md">English</a></p>

<p align="center"><b>Crea in un clic l'elenco di tutte le cartelle e i file di un percorso e lo salva in TXT ed Excel.</b><br>
Gratuito, senza installazione, per Windows e Mac.</p>

## Download

Scarica il programma direttamente dal sito di Xtreme Pc:

| Sistema | Download |
|---|---|
| Windows 10 / 11 (64 bit) | [**Scarica per Windows**](https://xtremepc.it/download/elenco-file/windows) |
| macOS 11 o successivo (Apple Silicon e Intel) | [**Scarica per Mac**](https://xtremepc.it/download/elenco-file/mac) |

Scheda del programma sul sito: [xtremepc.it/download#elenco-file](https://xtremepc.it/download#elenco-file). Tutti i programmi: [xtremepc.it/download](https://xtremepc.it/download).

![Elenco File: la schermata principale](docs/schermate/principale.png)

## Che cosa fa

Elenco File legge una cartella del tuo computer, con tutte le sue sottocartelle, e crea l'elenco completo di quello che contiene. Scegli tu quali informazioni esportare. L'elenco si salva in un file di testo, che si apre con qualsiasi programma, e in un file Excel pronto da filtrare, ordinare e sommare.

È utile per fare l'inventario di un archivio, controllare cosa c'è in un disco prima di un backup, trovare i file più pesanti o mandare a qualcuno l'elenco dei documenti di una cartella.

## Funzionalità

**Cosa elencare**
- Elenca cartelle e file di qualsiasi percorso, anche con tutte le sottocartelle
- Può fermarsi al primo livello, senza entrare nelle sottocartelle
- Può mostrare anche le cartelle nell'elenco, oppure solo i file
- Può includere o escludere i file e le cartelle nascosti e di sistema
- Voci ordinate per percorso, senza distinguere maiuscole e minuscole

**Informazioni esportate (a scelta)**
- Data di creazione (dove il sistema non la conosce compare «n/d»)
- Data dell'ultima modifica
- Dimensioni, in KB/MB/GB su base 1024 (come Esplora risorse)
- Estensione del file
- Per ogni cartella, la dimensione di tutto il contenuto

**Formati**
- File TXT (con le lettere accentate lette correttamente anche dal Blocco note di Windows)
- File Excel (.xlsx), oppure tutti e due i formati insieme
- Nome automatico dei file: `Elenco_<cartella>_<data e ora>`, così non si sovrascrivono mai

**Il file TXT**
- Intestazione con cartella elencata, data di creazione dell'elenco, numero di cartelle e di file, dimensione totale
- Colonne allineate, con il percorso in fondo a ogni riga
- Indica quanti elementi non leggibili (permessi) sono stati saltati

**Il file Excel**
- Tabella con filtri e intestazione fissa
- Date vere, ordinabili
- Colonna «Byte» con la dimensione esatta, per ordinare e sommare
- Foglio «Riepilogo» con cartella elencata, data, cartelle, file, dimensione totale ed elementi saltati
- Se le voci superano il limite di Excel (1.048.575 righe) il programma avvisa: l'elenco completo resta nel TXT

**Comodità**
- «Sfoglia…» per scegliere le cartelle, oppure si scrive o si incolla il percorso
- Cartella di salvataggio proposta di default (di solito la Scrivania)
- Contatore degli elementi trovati durante il lavoro, con il pulsante «Annulla»
- «Mostra» apre la cartella con il file creato
- Ricorda le scelte per la volta successiva
- Si chiude con «Chiudi il programma» o da solo qualche minuto dopo che hai chiuso la pagina
- Portatile: un unico programma, nessuna installazione, si può tenere anche su una chiavetta USB

## Altre schermate

![Elenco creato: riepilogo e file salvati](docs/schermate/elenco-creato.png)

*Finito il lavoro il programma mostra il riepilogo e i file creati, con il pulsante «Mostra» per aprirne la cartella.*

![Esempio di file TXT prodotto](docs/schermate/file-txt.png)

*Un esempio di file TXT: riepilogo in testa, colonne allineate e percorso in fondo a ogni riga.*

## Requisiti

- Windows 10 o 11 (64 bit), oppure macOS 11 Big Sur o successivo (Mac Apple Silicon e Intel)
- Un browser qualsiasi: il programma si usa da una pagina che si apre da sola

## Prima apertura

Il programma non è firmato da un editore riconosciuto, quindi la prima volta il sistema può chiedere una conferma.

**Windows.** Fai doppio clic su `ElencoFile.exe`. Se compare «Windows ha protetto il PC», clicca «Ulteriori informazioni» e poi «Esegui comunque».

**Mac.** Fai doppio clic su «Elenco File». Se il Mac dice che non può aprirlo perché lo sviluppatore non è verificato: clic destro (o Ctrl+clic) sull'app, «Apri», e conferma «Apri». Su macOS recenti: Impostazioni di Sistema > Privacy e sicurezza > «Apri comunque». Serve solo la prima volta. La prima volta che elenchi Scrivania, Documenti o Download il Mac può chiedere il permesso di accesso: rispondi «Consenti».

## Privacy

Il programma lavora solo sul tuo computer: la pagina nel browser è servita dal programma stesso (indirizzo 127.0.0.1, protetto da un codice casuale) e niente viene mandato su internet.

## Licenza

Gratuito, anche in azienda. Non è consentito modificare il programma né distribuirlo a pagamento. Condizioni complete in [LICENZA.txt](LICENZA.txt).

© 2026 Xtreme Pc s.a.s. di Ferrero Carlo & C.

## Per sviluppatori

Programma in Go (un solo eseguibile, la pagina è incorporata).

```bash
go run .      # avvia il programma e apre la pagina nel browser
go test ./... # prove automatiche
./build.sh    # crea in dist/ il programma per Windows e l'app per Mac
```

Con la variabile `ELENCOFILE_SENZA_BROWSER=1` il programma non apre il browser e stampa l'indirizzo nel terminale.
