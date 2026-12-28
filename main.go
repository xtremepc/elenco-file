// Elenco File: elenca cartelle e file di un percorso e li salva in TXT ed Excel.
// Un solo eseguibile, senza installazione: apre una pagina nel browser servita da questo programma (solo sul computer, 127.0.0.1).
package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed pagina.html
var pagina []byte

const versione = "1.0"

type richiesta struct {
	Cartella      string `json:"cartella"`
	Destinazione  string `json:"destinazione"`
	Sottocartelle bool   `json:"sottocartelle"`
	Cartelle      bool   `json:"cartelle"`
	Nascosti      bool   `json:"nascosti"`
	Creato        bool   `json:"creato"`
	Modificato    bool   `json:"modificato"`
	Dimensione    bool   `json:"dimensione"`
	Estensione    bool   `json:"estensione"`
	Txt           bool   `json:"txt"`
	Excel         bool   `json:"excel"`
}

type stato struct {
	InCorso   bool     `json:"in_corso"`
	Trovati   int64    `json:"trovati"`
	Fase      string   `json:"fase"`
	Errore    string   `json:"errore,omitempty"`
	File      []string `json:"file,omitempty"`
	Avviso    string   `json:"avviso,omitempty"`
	Riepilogo string   `json:"riepilogo,omitempty"`
}

type app struct {
	mu         sync.Mutex
	st         stato
	trovati    atomic.Int64
	annulla    context.CancelFunc
	ultimoPing atomic.Int64
	token      string
}

func esiste(p string) bool { _, err := os.Stat(p); return err == nil }

func main() {
	b := make([]byte, 16)
	rand.Read(b)
	a := &app{token: hex.EncodeToString(b)}
	a.ultimoPing.Store(time.Now().Unix())

	// porta fissa, così le scelte salvate dalla pagina restano da una volta all'altra; se è occupata, una qualsiasi
	ln, err := net.Listen("tcp", "127.0.0.1:47321")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		fmt.Println("Impossibile avviare:", err)
		os.Exit(1)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.home)
	mux.HandleFunc("/api/", a.api)
	url := fmt.Sprintf("http://%s/?t=%s", ln.Addr(), a.token)
	fmt.Println("Elenco File è aperto nel browser:", url)
	go a.sorveglia()
	if os.Getenv("ELENCOFILE_SENZA_BROWSER") == "" { // per le prove
		apriBrowser(url)
	}
	_ = http.Serve(ln, mux)
}

// sorveglia chiude il programma quando la pagina non risponde più da 3 minuti (scheda chiusa) e non c'è un lavoro in corso.
// I browser rallentano i timer delle schede in secondo piano fino a uno al minuto: per questo 3 minuti.
func (a *app) sorveglia() {
	for range time.Tick(15 * time.Second) {
		a.mu.Lock()
		occupato := a.st.InCorso
		a.mu.Unlock()
		if !occupato && time.Now().Unix()-a.ultimoPing.Load() > 180 {
			os.Exit(0)
		}
	}
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(pagina)
}

func scriviJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func (a *app) api(w http.ResponseWriter, r *http.Request) {
	// solo la nostra pagina: un altro sito aperto nel browser non conosce il codice
	if r.Header.Get("X-Token") != a.token {
		http.Error(w, "non autorizzato", http.StatusForbidden)
		return
	}
	a.ultimoPing.Store(time.Now().Unix())
	switch r.URL.Path {
	case "/api/inizio":
		scriviJSON(w, map[string]string{"destinazione": cartellaPredefinita(), "versione": versione})
	case "/api/ping":
		scriviJSON(w, map[string]bool{"ok": true})
	case "/api/scegli":
		var q struct{ Titolo, Partenza string }
		json.NewDecoder(r.Body).Decode(&q)
		p, err := scegliCartella(q.Titolo, q.Partenza)
		if err != nil {
			scriviJSON(w, map[string]string{"errore": "Non riesco ad aprire la finestra: scrivi il percorso a mano."})
			return
		}
		scriviJSON(w, map[string]string{"percorso": p})
	case "/api/avvia":
		var q richiesta
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			http.Error(w, "richiesta non valida", 400)
			return
		}
		scriviJSON(w, map[string]string{"errore": a.avvia(q)})
	case "/api/stato":
		a.mu.Lock()
		s := a.st
		a.mu.Unlock()
		s.Trovati = a.trovati.Load()
		scriviJSON(w, s)
	case "/api/annulla":
		a.mu.Lock()
		if a.annulla != nil {
			a.annulla()
		}
		a.mu.Unlock()
		scriviJSON(w, map[string]bool{"ok": true})
	case "/api/mostra":
		var q struct{ File string }
		json.NewDecoder(r.Body).Decode(&q)
		a.mu.Lock()
		ok := false
		for _, f := range a.st.File {
			ok = ok || f == q.File
		}
		a.mu.Unlock()
		if ok {
			mostraNelFinder(q.File)
		}
		scriviJSON(w, map[string]bool{"ok": ok})
	case "/api/esci":
		scriviJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
	default:
		http.NotFound(w, r)
	}
}

var nonValidi = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]+`)

// nomeFile: Elenco_<cartella>_<data>, senza caratteri che Windows non accetta
func nomeFile(cartella string, t time.Time) string {
	n := filepath.Base(cartella)
	if n == "." || n == string(filepath.Separator) || n == "" || len(n) <= 3 && filepath.VolumeName(cartella) != "" {
		n = "disco"
	}
	n = nonValidi.ReplaceAllString(n, "_")
	if len([]rune(n)) > 60 {
		n = string([]rune(n)[:60])
	}
	return "Elenco_" + n + "_" + t.Format("2006-01-02_15-04-05")
}

func (a *app) avvia(q richiesta) string {
	st, err := os.Stat(q.Cartella)
	if q.Cartella == "" || err != nil || !st.IsDir() {
		return "La cartella da elencare non esiste."
	}
	if d, err := os.Stat(q.Destinazione); q.Destinazione == "" || err != nil || !d.IsDir() {
		return "La cartella dove salvare non esiste."
	}
	if !q.Txt && !q.Excel {
		return "Scegli almeno un formato: TXT o Excel."
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.st.InCorso {
		return "C'è già un elenco in preparazione."
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.annulla = cancel
	a.trovati.Store(0)
	a.st = stato{InCorso: true, Fase: "Leggo cartelle e file…"}
	go a.lavora(ctx, q)
	return ""
}

func (a *app) fine(s stato) {
	a.mu.Lock()
	a.st = s
	a.annulla = nil
	a.mu.Unlock()
}

func (a *app) fase(f string) {
	a.mu.Lock()
	a.st.Fase = f
	a.mu.Unlock()
}

func (a *app) lavora(ctx context.Context, q richiesta) {
	defer func() {
		if p := recover(); p != nil {
			a.fine(stato{Errore: fmt.Sprint("Errore imprevisto: ", p)})
		}
	}()
	res, err := Scansiona(ctx, q.Cartella, Opzioni{Sottocartelle: q.Sottocartelle, Cartelle: q.Cartelle, Nascosti: q.Nascosti}, &a.trovati)
	if errors.Is(err, context.Canceled) {
		a.fine(stato{Errore: "Annullato."})
		return
	}
	if err != nil {
		a.fine(stato{Errore: "Non riesco a leggere la cartella: " + err.Error()})
		return
	}
	col := Colonne{Creato: q.Creato, Modificato: q.Modificato, Dimensione: q.Dimensione, Estensione: q.Estensione}
	base := filepath.Join(q.Destinazione, nomeFile(res.Radice, res.Iniziato))
	out := stato{Trovati: int64(len(res.Voci))}
	if q.Txt {
		a.fase("Scrivo il file TXT…")
		if err := ScriviTxt(base+".txt", res, col); err != nil {
			a.fine(stato{Errore: "Non riesco a salvare il TXT: " + err.Error()})
			return
		}
		out.File = append(out.File, base+".txt")
	}
	if q.Excel {
		a.fase("Scrivo il file Excel…")
		fuori, err := ScriviExcel(base+".xlsx", res, col)
		if err != nil {
			a.fine(stato{Errore: "Non riesco a salvare l'Excel: " + err.Error(), File: out.File})
			return
		}
		out.File = append(out.File, base+".xlsx")
		if fuori > 0 {
			out.Avviso = fmt.Sprintf("Excel arriva al massimo a %s righe: %s voci sono solo nel TXT.", Migliaia(maxRigheExcel), Migliaia(int64(fuori)))
		}
	}
	out.Riepilogo = fmt.Sprintf("%s cartelle e %s file, %s in tutto.", Migliaia(int64(res.NCart)), Migliaia(int64(res.NFile)), Dimensione(res.Totale))
	if res.Saltati > 0 {
		out.Riepilogo += fmt.Sprintf(" %s elementi non leggibili (permessi) sono stati saltati.", Migliaia(int64(res.Saltati)))
	}
	a.fine(out)
}
