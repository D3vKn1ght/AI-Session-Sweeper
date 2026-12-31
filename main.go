package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func run() error {
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "AISweep - AI Session Sweeper\nUsage: aisweep [options]")
		flag.PrintDefaults()
		fmt.Fprintln(flag.CommandLine.Output(), "Opt-in -tool: cline, roo, kilo, vscode, vscode-insiders, vscodium, windsurf, trae, openclaw, droid, claude-debug, claude-cache, codex-log")
	}
	tool := flag.String("tool", "all", "all, files (all file sources), claude, codex, antigravity, gemini, copilot, continue, pi, qwen, cursor, devin or opencode")
	days := flag.Int("days", 0, "minimum file age in days (0 includes all, positive values skip OpenCode and Devin)")
	id := flag.String("id", "", "exact session ID")
	apply := flag.Bool("delete", false, "permanently delete ALL sessions by default (OpenCode includes children)")
	backup := flag.Bool("backup", false, "save selected files to a ZIP before deletion or alone")
	restore := flag.String("restore", "", "restore a backup by filename without overwriting")
	list := flag.Bool("list-backups", false, "list local archives")
	jsonOut := flag.Bool("json", false, "print inventory as JSON")
	interactive := flag.Bool("tui", false, "interactive terminal selection")
	minSize := flag.Int64("min-mib", 0, "minimum file size in MiB")
	keep := flag.Int("keep", 0, "skip newest N matches per tool")
	version := flag.Bool("version", false, "print version")
	web := flag.Bool("web", false, "launch local browser UI")
	headless := flag.Bool("no-open", false, "only print private URL with -web")
	flag.Parse()
	if *interactive && (*backup || *apply) {
		return errors.New("-tui asks for its own action")
	}
	if *version {
		fmt.Println(versionName)
		return nil
	}
	if *minSize < 0 || *minSize > 1<<40 || *keep < 0 {
		return errors.New("invalid filter")
	}
	if *jsonOut && (*backup || *apply || *interactive) {
		return errors.New("-json is preview only")
	}
	if flag.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *days < 0 || *days > 100000 {
		return errors.New("invalid -days (expected 0..100000)")
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	if *web {
		if flag.NFlag() != 1 && !(flag.NFlag() == 2 && *headless) {
			return errors.New("use -web alone or with -no-open")
		}
		return serveWeb(home, !*headless)
	}
	if *headless {
		return errors.New("-no-open needs -web")
	}
	if *restore != "" || *list {
		if flag.NFlag() != 1 {
			return errors.New("use backup management flags alone")
		}
		if *list {
			names, err := archives(home)
			for _, n := range names {
				fmt.Println(n)
			}
			return err
		}
		return restoreZip(home, *restore)
	}
	var cutoff time.Time
	if *days > 0 {
		cutoff = time.Now().Add(-time.Duration(*days) * 24 * time.Hour)
	}
	var plan []item
	known := false
	for _, s := range available(home, *tool) {
		if *tool != "all" && *tool != "files" && *tool != s.tool {
			continue
		}
		known = true
		items, e := scan(s, cutoff, *id)
		if e != nil {
			return e
		}
		plan = append(plan, items...)
	}
	var commands []deletion
	for _, cli := range clients {
		if *tool != cli.name && *tool != "all" {
			continue
		}
		known = true
		if *days > 0 || *backup || *interactive || *minSize > 0 || *keep > 0 {
			if *tool == "all" {
				continue
			}
			return fmt.Errorf("%s only supports -id, -json or -delete", cli.name)
		}
		jobs, err := cli.list(*id, *tool == "all")
		if err != nil {
			return fmt.Errorf("%s: %w", cli.name, err)
		}
		commands = append(commands, jobs...)
	}
	if !known {
		return errors.New("unknown tool")
	}
	plan = filter(plan, *minSize<<20, *keep)
	if *jsonOut {
		rows := describe(plan)
		for _, cmd := range commands {
			rows = append(rows, cmd.row)
		}
		return json.NewEncoder(os.Stdout).Encode(rows)
	}
	for _, job := range commands {
		fmt.Printf("%s %q %q %q\n", job.row.Tool, job.row.ID, job.row.Path, job.row.Title)
	}
	if *interactive {
		return terminal(home, plan)
	}
	fmt.Printf("%d CLI sessions, ", len(commands))
	var size int64
	for _, i := range plan {
		size += i.info.Size()
		fmt.Printf("%s %s %10d %q\n", i.src.tool, i.info.ModTime().Format(time.DateOnly), i.info.Size(), filepath.Join(i.src.base, i.name))
	}
	fmt.Printf("%d files, %.2f MiB\n", len(plan), float64(size)/(1<<20))
	if *backup && len(plan) > 0 && *apply {
		name, err := protect(home, plan, true)
		if err != nil {
			return err
		}
		fmt.Printf("Backup: %s; removed %d files\n", name, len(plan))
		return nil
	}
	if *backup && len(plan) > 0 {
		name, err := saveZip(home, plan)
		if err != nil {
			return err
		}
		fmt.Println("Backup:", name)
		if !*apply {
			return nil
		}
	}
	if !*apply {
		fmt.Println("Preview only")
		return nil
	}
	for _, job := range commands {
		if err := job.run(); err != nil {
			return err
		}
	}
	for n, i := range plan {
		if e := i.remove(); e != nil {
			return fmt.Errorf("stopped after %d deletions: %w", n, e)
		}
	}
	fmt.Printf("Deleted %d files\n", len(plan))
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
