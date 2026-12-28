package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func dataCreazione(info fs.FileInfo) time.Time {
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Birthtimespec.Sec > 0 {
		return time.Unix(st.Birthtimespec.Sec, st.Birthtimespec.Nsec)
	}
	return time.Time{}
}

func nascosto(nome string, info fs.FileInfo) bool {
	if strings.HasPrefix(nome, ".") {
		return true
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Flags&0x8000 != 0 // UF_HIDDEN (cartelle nascoste dal Finder, es. ~/Library)
}

// scegliCartella apre la finestra del Finder. "" se si annulla.
func scegliCartella(titolo, partenza string) (string, error) {
	script := []string{"-e", "activate"}
	cmd := `POSIX path of (choose folder with prompt "` + strings.ReplaceAll(titolo, `"`, `'`) + `"`
	if st, err := os.Stat(partenza); err == nil && st.IsDir() {
		cmd += ` default location (POSIX file "` + strings.ReplaceAll(partenza, `"`, `\"`) + `")`
	}
	script = append(script, "-e", cmd+")")
	out, err := exec.Command("osascript", script...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && strings.Contains(string(ee.Stderr), "-128") {
			return "", nil // annullato
		}
		return "", err
	}
	p := strings.TrimSpace(string(out))
	if len(p) > 1 {
		p = strings.TrimSuffix(p, "/")
	}
	return p, nil
}

func apriBrowser(url string) { _ = exec.Command("open", url).Start() }

func mostraNelFinder(file string) { _ = exec.Command("open", "-R", file).Start() }

func cartellaPredefinita() string {
	home, _ := os.UserHomeDir()
	if d := filepath.Join(home, "Desktop"); esiste(d) {
		return d
	}
	return home
}
