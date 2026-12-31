package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

const versionName = "1.0.0"

type Row struct {
	Tool, ID, Path, Title string
	Size, Modified        int64
	External, Recent      bool
}

func filter(items []item, min int64, keep int) []item {
	sort.SliceStable(items, func(i, j int) bool { return items[i].info.ModTime().After(items[j].info.ModTime()) })
	counts := map[string]int{}
	result := []item{}
	for _, i := range items {
		counts[i.src.tool]++
		if counts[i.src.tool] > keep && i.info.Size() >= min {
			result = append(result, i)
		}
	}
	return result
}
func describe(items []item) []Row {
	rows := []Row{}
	for _, i := range items {
		id := i.src.pattern.FindStringSubmatch(i.name)[1]
		rows = append(rows, Row{Tool: i.src.tool, Path: filepath.Join(i.src.base, i.name), ID: id, Size: i.info.Size(), Modified: i.info.ModTime().UnixMilli(), Recent: time.Since(i.info.ModTime()) < 10*time.Minute})
	}
	return rows
}
func terminal(home string, items []item) error {
	for n, i := range items {
		fmt.Printf("%4d  %-12s %9.2f MiB %s %q\n", n+1, i.src.tool, float64(i.info.Size())/(1<<20), i.info.ModTime().Format(time.DateOnly), i.name)
	}
	if len(items) == 0 {
		return nil
	}
	fmt.Print("Select file numbers (1,3,5) or q: ")
	var answer string
	if _, err := fmt.Scanln(&answer); err != nil {
		return err
	}
	if answer == "q" {
		return nil
	}
	var selected []item
	seen := map[int]bool{}
	for _, v := range strings.Split(answer, ",") {
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 || n > len(items) || seen[n] {
			return errors.New("invalid selection")
		}
		seen[n] = true
		selected = append(selected, items[n-1])
	}
	fmt.Print("Type BACKUP or DELETE (backs up first): ")
	if _, e := fmt.Scanln(&answer); e != nil {
		return e
	}
	if answer != "DELETE" && answer != "BACKUP" {
		return nil
	}
	name, e := protect(home, selected, answer == "DELETE")
	fmt.Println(name)
	return e
}
func available(home, tool string) []source {
	base := sources(home)
	if tool == "all" || tool == "files" {
		return base
	}
	return append(base, extra(home)...)
}
func extra(home string) []source {
	config := os.Getenv("XDG_CONFIG_HOME")
	if runtime.GOOS == "windows" {
		config = os.Getenv("APPDATA")
	}
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	var out []source
	for _, v := range [][2]string{{"cline", "saoudrizwan.claude-dev"}, {"roo", "rooveterinaryinc.roo-cline"}, {"kilo", "kilocode.kilo-code"}} {
		out = append(out, source{v[0], filepath.Join(config, "Code", "User", "globalStorage", v[1]), "tasks", 2, regexp.MustCompile("^tasks/(" + uuid + "|[0-9]{10,16})/api_conversation_history[.]json$")})
	}
	for _, v := range [][2]string{{"vscode", "Code"}, {"vscode-insiders", "Code - Insiders"}, {"windsurf", "Windsurf"}, {"trae", "Trae"}, {"vscodium", "VSCodium"}} {
		out = append(out, source{v[0], filepath.Join(config, v[1], "User"), "workspaceStorage", 3, regexp.MustCompile("^workspaceStorage/[a-f0-9]{32}/chatSessions/(" + uuid + ")[.]jsonl?$")})
	}
	return append(out,
		source{"openclaw", filepath.Join(home, ".openclaw"), "agents", 3, regexp.MustCompile("^agents/[^/]+/sessions/(" + uuid + ")[.]jsonl$")},
		source{"droid", filepath.Join(home, ".factory"), "sessions", 2, regexp.MustCompile("^sessions/[^/]+/(" + uuid + ")[.]jsonl$")},
		source{"claude-cache", filepath.Join(home, ".claude"), "paste-cache", 1, regexp.MustCompile("^paste-cache/([a-f0-9]{8,64})[.]txt$")},
		source{"claude-debug", filepath.Join(home, ".claude"), "debug", 1, regexp.MustCompile("^debug/(" + uuid + ")[.]txt$")},
		source{"codex-log", filepath.Join(home, ".codex"), "log", 1, regexp.MustCompile("^log/(codex-tui)[.]log$")},
	)
}
