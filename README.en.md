<p align="center">
  <img src="per-il-sito/elenco-file-icona-256.png" alt="Elenco File icon" width="112">
</p>

<h1 align="center">Elenco File</h1>

<p align="center"><a href="README.md">Italiano</a> | <b>English</b></p>

<p align="center"><b>Creates, in one click, a list of all the folders and files in a location and saves it as TXT and Excel.</b><br>
Free, no installation, for Windows and Mac.</p>

> Note: the program's interface is in Italian only. Button names are shown below in Italian, with the English translation in brackets.

## Download

Download the program directly from the Xtreme Pc website (pages in Italian):

| System | Download |
|---|---|
| Windows 10 / 11 (64-bit) | [**Download for Windows**](https://xtremepc.it/download/elenco-file/windows) |
| macOS 11 or later (Apple Silicon and Intel) | [**Download for Mac**](https://xtremepc.it/download/elenco-file/mac) |

Program page on the website: [xtremepc.it/download#elenco-file](https://xtremepc.it/download#elenco-file) (page in Italian). All programs: [xtremepc.it/download](https://xtremepc.it/download) (page in Italian).

![Elenco File: the main screen](docs/schermate/principale.png)

## What it does

Elenco File reads a folder on your computer, including all its subfolders, and creates a complete list of what it contains. You choose which information to export. The list is saved as a text file, which opens with any program, and as an Excel file ready to filter, sort and sum.

It is useful for taking inventory of an archive, checking what is on a disk before a backup, finding the largest files, or sending someone the list of documents in a folder.

## Features

**What to list**
- Lists the folders and files of any location, including all subfolders
- Can stop at the first level, without entering subfolders
- Can show folders in the list as well, or files only
- Can include or exclude hidden and system files and folders
- Entries sorted by path, case-insensitive

**Information exported (your choice)**
- Creation date (where the system does not know it, «n/d» appears)
- Date of last modification
- Size, in KB/MB/GB on a base of 1024 (like Windows Explorer)
- File extension
- For each folder, the size of all its contents

**Formats**
- TXT file (accented letters are read correctly even by Windows Notepad)
- Excel file (.xlsx), or both formats together
- Automatic file name: `Elenco_<folder>_<date and time>`, so files are never overwritten

**The TXT file**
- Header with the folder listed, the date the list was created, the number of folders and files, and the total size
- Aligned columns, with the path at the end of each line
- Shows how many unreadable items (permissions) were skipped

**The Excel file**
- Table with filters and a frozen header row
- Real, sortable dates
- «Byte» column with the exact size, for sorting and summing
- «Riepilogo» ("Summary") sheet with the folder listed, date, folders, files, total size and skipped items
- If the entries exceed Excel's limit (1,048,575 rows) the program warns you: the complete list stays in the TXT

**Convenience**
- «Sfoglia…» ("Browse…") to choose folders, or type or paste the path
- Default save folder proposed (usually the Desktop)
- Counter of items found while it works, with the «Annulla» ("Cancel") button
- «Mostra» ("Show") opens the folder with the created file
- Remembers your choices for next time
- Closes with «Chiudi il programma» ("Close the program") or by itself a few minutes after you close the page
- Portable: a single program, no installation, can even be kept on a USB stick

## More screenshots

![List created: summary and saved files](docs/schermate/elenco-creato.png)

*When the work is done, the program shows the summary and the files created, with the «Mostra» ("Show") button to open their folder.*

![Example of a TXT file produced](docs/schermate/file-txt.png)

*An example TXT file: summary at the top, aligned columns and the path at the end of each line.*

## Requirements

- Windows 10 or 11 (64-bit), or macOS 11 Big Sur or later (Apple Silicon and Intel Macs)
- Any browser: the program is used from a page that opens by itself

## First launch

The program is not signed by a recognised publisher, so the first time the system may ask for confirmation.

**Windows.** Double-click `ElencoFile.exe`. If «Windows protected your PC» appears, click «More info» and then «Run anyway».

**Mac.** Double-click «Elenco File». If the Mac says it cannot open it because the developer is not verified: right-click (or Ctrl-click) the app, choose «Open», and confirm «Open». On recent macOS: System Settings > Privacy & Security > «Open Anyway». This is only needed the first time. The first time you list Desktop, Documents or Downloads, the Mac may ask for access permission: answer «Allow».

## Privacy

The program works only on your computer: the page in the browser is served by the program itself (address 127.0.0.1, protected by a random code) and nothing is sent over the internet.

## Licence

Free, including for business use. Modifying the program or distributing it for a fee is not allowed. Full terms in [LICENZA.txt](LICENZA.txt) (the licence text is in Italian; in short: free to use, modifications not allowed).

© 2026 Xtreme Pc s.a.s. di Ferrero Carlo & C.

## For developers

Program written in Go (a single executable, the page is embedded).

```bash
go run .      # starts the program and opens the page in the browser
go test ./... # automated tests
./build.sh    # builds the Windows program and the Mac app in dist/
```

With the environment variable `ELENCOFILE_SENZA_BROWSER=1` the program does not open the browser and prints the address in the terminal.
