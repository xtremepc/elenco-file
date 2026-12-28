package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// Colonne che si possono scegliere.
type Colonne struct {
	Creato     bool
	Modificato bool
	Dimensione bool
	Estensione bool
}

const formatoData = "02/01/2006 15:04"

// limite di righe di un foglio Excel (meno l'intestazione)
const maxRigheExcel = 1048575

func tipo(v Voce) string {
	if v.Cartella {
		return "Cartella"
	}
	return "File"
}

func data(t time.Time) string {
	if t.IsZero() {
		return "n/d"
	}
	return t.Format(formatoData)
}

// ScriviTxt: intestazione con il riepilogo, poi una riga per voce con le colonne allineate e il percorso in fondo.
func ScriviTxt(file string, r *Risultato, c Colonne) error {
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	w.WriteString("\xEF\xBB\xBF") // così il Blocco note di Windows riconosce le lettere accentate

	intest := []string{"Tipo"}
	if c.Estensione {
		intest = append(intest, "Estensione")
	}
	if c.Dimensione {
		intest = append(intest, "Dimensione")
	}
	if c.Creato {
		intest = append(intest, "Creato")
	}
	if c.Modificato {
		intest = append(intest, "Modificato")
	}
	righe := make([][]string, 0, len(r.Voci))
	for _, v := range r.Voci {
		riga := []string{tipo(v)}
		if c.Estensione {
			riga = append(riga, v.Estensione)
		}
		if c.Dimensione {
			riga = append(riga, Dimensione(v.Byte))
		}
		if c.Creato {
			riga = append(riga, data(v.Creato))
		}
		if c.Modificato {
			riga = append(riga, data(v.Modificato))
		}
		righe = append(righe, riga)
	}
	larg := make([]int, len(intest))
	for i, h := range intest {
		larg[i] = utf8.RuneCountInString(h)
	}
	for _, riga := range righe {
		for i, s := range riga {
			larg[i] = max(larg[i], utf8.RuneCountInString(s))
		}
	}
	// la dimensione si allinea a destra, il resto a sinistra
	dimCol := -1
	for i, h := range intest {
		if h == "Dimensione" {
			dimCol = i
		}
	}
	riga := func(celle []string, percorso string) {
		for i, s := range celle {
			pad := strings.Repeat(" ", larg[i]-utf8.RuneCountInString(s))
			if i == dimCol {
				w.WriteString(pad + s)
			} else {
				w.WriteString(s + pad)
			}
			w.WriteString("   ")
		}
		w.WriteString(percorso + "\r\n")
	}

	fmt.Fprintf(w, "Elenco di: %s\r\n", r.Radice)
	fmt.Fprintf(w, "Creato il: %s\r\n", r.Iniziato.Format(formatoData))
	fmt.Fprintf(w, "Cartelle: %s   File: %s   Dimensione totale: %s\r\n", Migliaia(int64(r.NCart)), Migliaia(int64(r.NFile)), Dimensione(r.Totale))
	if r.Saltati > 0 {
		fmt.Fprintf(w, "Non leggibili (permessi): %s\r\n", Migliaia(int64(r.Saltati)))
	}
	w.WriteString("\r\n")
	riga(intest, "Percorso")
	sep := make([]string, len(intest))
	for i := range sep {
		sep[i] = strings.Repeat("-", larg[i])
	}
	riga(sep, "--------")
	for i, v := range r.Voci {
		riga(righe[i], v.Rel)
	}
	return w.Flush()
}

// ScriviExcel: foglio «Elenco» come tabella con i filtri, date vere e dimensione in byte per ordinare e sommare.
// Restituisce quante voci non ci sono state (oltre il limite di Excel).
func ScriviExcel(file string, r *Risultato, c Colonne) (int, error) {
	x := excelize.NewFile()
	defer x.Close()
	const foglio = "Elenco"
	x.SetSheetName("Sheet1", foglio)
	sw, err := x.NewStreamWriter(foglio)
	if err != nil {
		return 0, err
	}
	fmtData := "dd/mm/yyyy hh:mm"
	stData, _ := x.NewStyle(&excelize.Style{CustomNumFmt: &fmtData})
	fmtNum := "#,##0"
	stNum, _ := x.NewStyle(&excelize.Style{CustomNumFmt: &fmtNum})
	stDim, _ := x.NewStyle(&excelize.Style{Alignment: &excelize.Alignment{Horizontal: "right"}})

	type col struct {
		nome  string
		larg  float64
		valor func(Voce) any
	}
	cols := []col{
		{"Percorso", 60, func(v Voce) any { return v.Rel }},
		{"Nome", 35, func(v Voce) any { return v.Nome }},
		{"Tipo", 10, func(v Voce) any { return tipo(v) }},
	}
	if c.Estensione {
		cols = append(cols, col{"Estensione", 12, func(v Voce) any { return v.Estensione }})
	}
	if c.Dimensione {
		cols = append(cols,
			col{"Dimensione", 14, func(v Voce) any { return excelize.Cell{StyleID: stDim, Value: Dimensione(v.Byte)} }},
			col{"Byte", 16, func(v Voce) any {
				if v.Byte < 0 {
					return nil
				}
				return excelize.Cell{StyleID: stNum, Value: v.Byte}
			}})
	}
	quando := func(t time.Time) any {
		if t.IsZero() {
			return nil
		}
		return excelize.Cell{StyleID: stData, Value: t.Local()}
	}
	if c.Creato {
		cols = append(cols, col{"Creato", 17, func(v Voce) any { return quando(v.Creato) }})
	}
	if c.Modificato {
		cols = append(cols, col{"Modificato", 17, func(v Voce) any { return quando(v.Modificato) }})
	}
	for i, cl := range cols {
		if err := sw.SetColWidth(i+1, i+1, cl.larg); err != nil {
			return 0, err
		}
	}
	if err := sw.SetPanes(&excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return 0, err
	}
	intest := make([]any, len(cols))
	for i, cl := range cols {
		intest[i] = cl.nome
	}
	if err := sw.SetRow("A1", intest); err != nil {
		return 0, err
	}
	voci := r.Voci
	fuori := 0
	if len(voci) > maxRigheExcel {
		fuori = len(voci) - maxRigheExcel
		voci = voci[:maxRigheExcel]
	}
	for i, v := range voci {
		valori := make([]any, len(cols))
		for j, cl := range cols {
			valori[j] = cl.valor(v)
		}
		cella, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := sw.SetRow(cella, valori); err != nil {
			return 0, err
		}
	}
	fine, _ := excelize.CoordinatesToCellName(len(cols), max(len(voci)+1, 2))
	if err := sw.AddTable(&excelize.Table{Range: "A1:" + fine, Name: "TabellaElenco", StyleName: "TableStyleLight9"}); err != nil {
		return 0, err
	}
	if err := sw.Flush(); err != nil {
		return 0, err
	}

	// secondo foglio: il riepilogo
	info := "Riepilogo"
	x.NewSheet(info)
	grassetto, _ := x.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	righe := [][]any{
		{"Elenco di", r.Radice},
		{"Creato il", r.Iniziato.Format(formatoData)},
		{"Cartelle", r.NCart},
		{"File", r.NFile},
		{"Dimensione totale", Dimensione(r.Totale)},
	}
	if r.Saltati > 0 {
		righe = append(righe, []any{"Non leggibili (permessi)", r.Saltati})
	}
	if fuori > 0 {
		righe = append(righe, []any{"Non entrate in Excel (limite di righe)", fuori})
	}
	for i, rg := range righe {
		cella, _ := excelize.CoordinatesToCellName(1, i+1)
		x.SetSheetRow(info, cella, &rg)
		x.SetCellStyle(info, cella, cella, grassetto)
	}
	x.SetColWidth(info, "A", "A", 38)
	x.SetColWidth(info, "B", "B", 70)
	x.SetActiveSheet(0)
	return fuori, x.SaveAs(file)
}
