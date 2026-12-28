//go:build !darwin && !windows

package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"time"
)

func dataCreazione(fs.FileInfo) time.Time { return time.Time{} }

func nascosto(nome string, _ fs.FileInfo) bool { return strings.HasPrefix(nome, ".") }

func scegliCartella(string, string) (string, error) {
	return "", errors.New("scrivi il percorso a mano")
}

func apriBrowser(url string) { _ = exec.Command("xdg-open", url).Start() }

func mostraNelFinder(string) {}

func cartellaPredefinita() string { h, _ := os.UserHomeDir(); return h }
