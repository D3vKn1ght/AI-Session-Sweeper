package main

import (
	"errors"
	"fmt"
	"io"

	"os/exec"
	"strings"
	"sync"
	"time"
)

type App struct {
	mu       sync.Mutex
	home     string
	files    []item
	jobs     []deletion
	revision int
}
type Inventory struct {
	Rows              []Row
	Backups, Warnings []string
	Revision          int
	Vault, Version    string
}

func (a *App) Scan(extraSources bool) Inventory {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.files = nil
	a.jobs = nil
	a.revision++
	result := Inventory{Revision: a.revision, Vault: vault(a.home), Version: versionName, Warnings: []string{}}
	list := sources(a.home)
	if extraSources {
		list = extra(a.home)
	}
	for _, s := range list {
		items, e := scan(s, time.Time{}, "")
		if e != nil {
			result.Warnings = append(result.Warnings, s.tool+": "+e.Error())
			continue
		}
		a.files = append(a.files, items...)
	}
	a.files = filter(a.files, 0, 0)
	result.Rows = describe(a.files)
	if !extraSources {
		for _, c := range clients {
			if _, e := exec.LookPath(c.name); e != nil {
				continue
			}
			jobs, e := c.list("", false)
			if e != nil {
				result.Warnings = append(result.Warnings, c.name+": "+e.Error())
				continue
			}
			for _, j := range jobs {
				result.Rows = append(result.Rows, j.row)
				a.jobs = append(a.jobs, j)
			}
		}
	}
	names, e := archives(a.home)
	if e != nil {
		result.Warnings = append(result.Warnings, e.Error())
	}
	result.Backups = names
	return result
}
func (a *App) Preview(revision, index int) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.revision != revision || index < 0 || index >= len(a.files) {
		return "", errors.New("invalid snapshot")
	}
	i := a.files[index]
	if strings.HasSuffix(i.name, ".pb") {
		return "", errors.New("Binary Protobuf")
	}
	f, e := i.open()
	if e != nil {
		return "", e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 32768))
	return strings.ToValidUTF8(string(b), "ï¿½"), e
}
func (a *App) Apply(revision int, indices []int, action string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if revision != a.revision || len(indices) == 0 {
		return "", errors.New("invalid snapshot")
	}
	var items []item
	seen := map[int]bool{}
	for _, n := range indices {
		if n < 0 || n >= len(a.files) || seen[n] {
			return "", errors.New("invalid selection")
		}
		seen[n] = true
		items = append(items, a.files[n])
	}
	if action != "backup" && action != "delete" && action != "purge" {
		return "", errors.New("invalid action")
	}
	a.revision++
	if action == "purge" {
		for _, i := range items {
			if time.Since(i.info.ModTime()) < 10*time.Minute {
				return "", errors.New("recent file protected (10 min)")
			}
		}
		for n, i := range items {
			if err := i.remove(); err != nil {
				return "", fmt.Errorf("%d removed: %w", n, err)
			}
		}
		return "", nil
	}
	return protect(a.home, items, action == "delete")
}
func (a *App) Restore(name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.revision++
	return restoreZip(a.home, name)
}
func (a *App) External(revision, index int, id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := index - len(a.files)
	if revision != a.revision || n < 0 || n >= len(a.jobs) || id != a.jobs[n].row.ID {
		return fmt.Errorf("invalid session")
	}
	a.revision++
	return a.jobs[n].run()
}
