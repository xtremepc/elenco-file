package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func prepara(t *testing.T) string {
	d := t.TempDir()
	scrivi := func(rel string, n int) {
		p := filepath.Join(d, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(strings.Repeat("x", n)), 0o644)
	}
	scrivi("Fatture/2026/gennaio.PDF", 1500)
	scrivi("Fatture/2026/febbraio.pdf", 500)
	scrivi("Fatture/note", 10)
	scrivi("città è.txt", 3)
	scrivi(".nascosto", 7)
	scrivi(".git/config", 9)
	return d
}

func TestScansione(t *testing.T) {
	d := prepara(t)
	r, err := Scansiona(context.Background(), d, Opzioni{Sottocartelle: true, Cartelle: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var rel []string
	byRel := map[string]Voce{}
	for _, v := range r.Voci {
		rel = append(rel, v.Rel)
		byRel[v.Rel] = v
	}
	sep := string(filepath.Separator)
	want := []string{"città è.txt", "Fatture", "Fatture" + sep + "2026", "Fatture" + sep + "2026" + sep + "febbraio.pdf", "Fatture" + sep + "2026" + sep + "gennaio.PDF", "Fatture" + sep + "note"}
	if strings.Join(rel, "|") != strings.Join(want, "|") {
		t.Fatalf("voci: %q", rel)
	}
	if byRel["Fatture"].Byte != 2010 || byRel["Fatture"+sep+"2026"].Byte != 2000 {
		t.Errorf("dimensioni delle cartelle: %d %d", byRel["Fatture"].Byte, byRel["Fatture"+sep+"2026"].Byte)
	}
	if byRel["Fatture"+sep+"2026"+sep+"gennaio.PDF"].Estensione != "pdf" || byRel["Fatture"+sep+"note"].Estensione != "" {
		t.Error("estensione")
	}
	if r.NFile != 4 || r.NCart != 2 || r.Totale != 2013 {
		t.Errorf("conti: %d file %d cartelle %d byte", r.NFile, r.NCart, r.Totale)
	}
	if byRel["città è.txt"].Creato.IsZero() {
		t.Error("data di creazione mancante")
	}

	// nascosti inclusi
	r2, _ := Scansiona(context.Background(), d, Opzioni{Sottocartelle: true, Cartelle: true, Nascosti: true}, nil)
	if len(r2.Voci) != 9 {
		t.Errorf("con i nascosti: %d voci", len(r2.Voci))
	}
	// solo primo livello, solo file
	r3, _ := Scansiona(context.Background(), d, Opzioni{}, nil)
	if len(r3.Voci) != 1 || r3.Voci[0].Rel != "città è.txt" {
		t.Errorf("primo livello: %+v", r3.Voci)
	}
	// primo livello con cartelle: dimensione non nota
	r4, _ := Scansiona(context.Background(), d, Opzioni{Cartelle: true}, nil)
	if len(r4.Voci) != 2 || r4.Voci[1].Byte != -1 {
		t.Errorf("primo livello con cartelle: %+v", r4.Voci)
	}
}

func TestDimensione(t *testing.T) {
	for b, s := range map[int64]string{0: "0 byte", 1023: "1.023 byte", 1024: "1 KB", 1536: "1,5 KB", 1048575: "1 MB", 5 * 1 << 30: "5 GB", -1: ""} {
		if g := Dimensione(b); g != s {
			t.Errorf("%d: %q invece di %q", b, g, s)
		}
	}
	if Migliaia(-1234567) != "-1.234.567" {
		t.Error(Migliaia(-1234567))
	}
}

func TestEsportazioni(t *testing.T) {
	d := prepara(t)
	out := t.TempDir()
	r, _ := Scansiona(context.Background(), d, Opzioni{Sottocartelle: true, Cartelle: true}, nil)
	tutte := Colonne{Creato: true, Modificato: true, Dimensione: true, Estensione: true}

	if err := ScriviTxt(filepath.Join(out, "a.txt"), r, tutte); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(out, "a.txt"))
	txt := string(b)
	for _, s := range []string{"Elenco di: " + d, "Cartelle: 2   File: 4", "Estensione", "Creato", "Modificato", "1,5 KB", "città è.txt"} {
		if !strings.Contains(txt, s) {
			t.Errorf("nel TXT manca %q", s)
		}
	}
	ScriviTxt(filepath.Join(out, "b.txt"), r, Colonne{})
	b, _ = os.ReadFile(filepath.Join(out, "b.txt"))
	if strings.Contains(string(b), "Creato  ") || strings.Contains(string(b), "Estensione") {
		t.Error("colonne non scelte nel TXT")
	}

	if _, err := ScriviExcel(filepath.Join(out, "a.xlsx"), r, tutte); err != nil {
		t.Fatal(err)
	}
	x, err := excelize.OpenFile(filepath.Join(out, "a.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := x.GetRows("Elenco")
	if strings.Join(rows[0], ",") != "Percorso,Nome,Tipo,Estensione,Dimensione,Byte,Creato,Modificato" || len(rows) != 7 {
		t.Fatalf("Excel: %q (%d righe)", rows[0], len(rows))
	}
	if rows[2][2] != "Cartella" || rows[2][5] != "2,010" && rows[2][5] != "2.010" && rows[2][5] != "2010" {
		t.Errorf("riga cartella: %q", rows[2])
	}
	tipo, _ := x.GetCellType("Elenco", "G2")
	if tipo == excelize.CellTypeInlineString || tipo == excelize.CellTypeSharedString {
		t.Error("la data deve essere una data vera, non testo")
	}
	if v, _ := x.GetCellValue("Riepilogo", "B4"); v != "4" {
		t.Errorf("riepilogo file: %q", v)
	}
	ScriviExcel(filepath.Join(out, "b.xlsx"), r, Colonne{})
	x2, _ := excelize.OpenFile(filepath.Join(out, "b.xlsx"))
	rows, _ = x2.GetRows("Elenco")
	if strings.Join(rows[0], ",") != "Percorso,Nome,Tipo" {
		t.Errorf("solo le colonne base: %q", rows[0])
	}
}

func TestNomeFile(t *testing.T) {
	if n := nomeFile("/Users/a/Doc: prova?", testOra); n != "Elenco_Doc_ prova__2026-12-18_10-30-00" {
		t.Error(n)
	}
}

var testOra = mustTime("2026-12-18 10:30:00")

func mustTime(s string) time.Time {
	t, _ := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
	return t
}
