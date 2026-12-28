package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func dataCreazione(info fs.FileInfo) time.Time {
	if a, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, a.CreationTime.Nanoseconds())
	}
	return time.Time{}
}

func nascosto(nome string, info fs.FileInfo) bool {
	if a, ok := info.Sys().(*syscall.Win32FileAttributeData); ok && a.FileAttributes&(syscall.FILE_ATTRIBUTE_HIDDEN|0x4) != 0 {
		return true // nascosto o di sistema
	}
	return strings.HasPrefix(nome, ".")
}

func nascosta(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return c
}

// scegliCartella apre la finestra di Windows per scegliere una cartella. "" se si annulla.
func scegliCartella(titolo, partenza string) (string, error) {
	ps := `[Console]::OutputEncoding=[Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms;` +
		`$f=New-Object System.Windows.Forms.FolderBrowserDialog; $f.Description=$env:EF_TITOLO; $f.ShowNewFolderButton=$true;` +
		`if($env:EF_PARTENZA){$f.SelectedPath=$env:EF_PARTENZA};` +
		`$w=New-Object System.Windows.Forms.Form; $w.TopMost=$true;` +
		`if($f.ShowDialog($w) -eq 'OK'){ $f.SelectedPath }`
	c := nascosta(exec.Command("powershell", "-NoProfile", "-STA", "-NonInteractive", "-Command", ps))
	c.Env = append(os.Environ(), "EF_TITOLO="+titolo, "EF_PARTENZA="+partenza)
	out, err := c.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func apriBrowser(url string) {
	_ = nascosta(exec.Command("rundll32", "url.dll,FileProtocolHandler", url)).Start()
}

func mostraNelFinder(file string) {
	c := exec.Command("explorer")
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer /select,"` + file + `"`}
	_ = c.Start()
}

func cartellaPredefinita() string {
	home, _ := os.UserHomeDir()
	for _, d := range []string{filepath.Join(home, "OneDrive", "Desktop"), filepath.Join(home, "Desktop")} {
		if esiste(d) {
			return d
		}
	}
	return home
}
