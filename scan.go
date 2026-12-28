package main

import (
	"context"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Voce è una cartella o un file trovato nella scansione.
type Voce struct {
	Rel        string    // percorso relativo alla cartella scelta
	Nome       string    // nome del file o della cartella
	Cartella   bool      // true = cartella
	Estensione string    // senza punto, minuscola ("" per cartelle e file senza estensione)
	Byte       int64     // per le cartelle: somma di tutto il contenuto
	Creato     time.Time // zero se il sistema non lo sa
	Modificato time.Time
}

// Opzioni della scansione.
type Opzioni struct {
	Sottocartelle bool // entra nelle sottocartelle
	Cartelle      bool // mette anche le cartelle nell'elenco
	Nascosti      bool // include file e cartelle nascosti
}

// Risultato della scansione.
type Risultato struct {
	Radice   string
	Voci     []Voce
	NFile    int
	NCart    int
	Totale   int64
	Saltati  int // cartelle o file non leggibili (permessi)
	Iniziato time.Time
}

// Scansiona legge la cartella radice. contatore si aggiorna durante il lavoro (per la barra di avanzamento).
func Scansiona(ctx context.Context, radice string, o Opzioni, contatore *atomic.Int64) (*Risultato, error) {
	radice = filepath.Clean(radice)
	r := &Risultato{Radice: radice, Iniziato: time.Now()}
	var tutte []Voce
	indice := map[string]int{} // percorso relativo della cartella -> posizione in tutte

	err := filepath.WalkDir(radice, func(p string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if p == radice {
				return err
			}
			r.Saltati++
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if p == radice {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			r.Saltati++
			return nil
		}
		if !o.Nascosti && nascosto(d.Name(), info) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(radice, p)
		v := Voce{Rel: rel, Nome: d.Name(), Cartella: d.IsDir(), Creato: dataCreazione(info), Modificato: info.ModTime()}
		if d.IsDir() {
			indice[rel] = len(tutte)
		} else {
			v.Byte = info.Size()
			if ext := filepath.Ext(d.Name()); ext != "" && ext != d.Name() {
				v.Estensione = strings.ToLower(strings.TrimPrefix(ext, "."))
			}
			// la dimensione di una cartella è la somma di quello che contiene
			for dir := filepath.Dir(rel); dir != "." && dir != string(filepath.Separator); dir = filepath.Dir(dir) {
				if i, ok := indice[dir]; ok {
					tutte[i].Byte += v.Byte
				}
			}
			r.Totale += v.Byte
		}
		tutte = append(tutte, v)
		if contatore != nil {
			contatore.Add(1)
		}
		if d.IsDir() && !o.Sottocartelle {
			// la cartella si elenca ma non si apre
			return fs.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// con le sottocartelle chiuse la loro dimensione non si conosce
	for _, v := range tutte {
		if v.Cartella {
			r.NCart++
			if !o.Cartelle {
				continue
			}
			if !o.Sottocartelle {
				v.Byte = -1
			}
		} else {
			r.NFile++
		}
		r.Voci = append(r.Voci, v)
	}
	sort.SliceStable(r.Voci, func(i, j int) bool {
		return strings.ToLower(r.Voci[i].Rel) < strings.ToLower(r.Voci[j].Rel)
	})
	return r, nil
}

// Dimensione leggibile: 1.234 byte, 12,3 KB, 4,5 MB, 1,2 GB (base 1024, come Esplora risorse). Negativa = non nota.
func Dimensione(b int64) string {
	if b < 0 {
		return ""
	}
	if b < 1024 {
		return Migliaia(b) + " byte"
	}
	unita := []string{"KB", "MB", "GB", "TB", "PB"}
	f := float64(b) / 1024
	i := 0
	for f >= 1023.95 && i < len(unita)-1 {
		f /= 1024
		i++
	}
	s := strings.TrimSuffix(strconv.FormatFloat(f, 'f', 1, 64), ".0")
	return strings.Replace(s, ".", ",", 1) + " " + unita[i]
}

// Migliaia: 1234567 -> "1.234.567"
func Migliaia(n int64) string {
	str := strconv.FormatInt(n, 10)
	out := []byte{}
	for i := range len(str) {
		if i > 0 && str[i-1] != '-' && (len(str)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, str[i])
	}
	return string(out)
}
