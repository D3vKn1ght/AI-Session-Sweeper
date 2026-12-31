package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"

	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const uuid = "[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}"

type source struct {
	tool, base, prefix string
	depth              int
	pattern            *regexp.Regexp
}

func sources(home string) []source {
	dir := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return filepath.Join(home, fallback)
	}
	claude := dir("CLAUDE_CONFIG_DIR", ".claude")
	codex := dir("CODEX_HOME", ".codex")
	rollout := "rollout-[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}-[0-9]{2}-[0-9]{2}-(" + uuid + ")[.]jsonl$"
	return []source{
		{"gemini", filepath.Join(home, ".gemini"), "tmp", 3, regexp.MustCompile("^tmp/[^/]+/chats/session-[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}-[0-9]{2}-([a-fA-F0-9]{8})[.]jsonl?$")},
		{"copilot", dir("COPILOT_HOME", ".copilot"), "session-state", 2, regexp.MustCompile("^session-state/(" + uuid + ")/events[.]jsonl$")},
		{"continue", filepath.Join(home, ".continue"), "sessions", 1, regexp.MustCompile("^sessions/(" + uuid + ")[.]json$")},
		{"pi", dir("PI_CODING_AGENT_DIR", ".pi/agent"), "sessions", 2, regexp.MustCompile("^sessions/[^/]+/[0-9T.Z:-]+_(" + uuid + ")[.]jsonl$")},
		{"qwen", filepath.Join(home, ".qwen"), "projects", 4, regexp.MustCompile("^projects/[^/]+/chats/(?:archive/)?(" + uuid + ")[.]jsonl$")},
		{"cursor", filepath.Join(home, ".cursor"), "projects", 4, regexp.MustCompile("^projects/[^/]+/agent-transcripts/" + uuid + "/(" + uuid + ")[.]jsonl$")},
		{"claude", claude, "projects", 2, regexp.MustCompile("^projects/[^/]+/(" + uuid + ")[.]jsonl$")},
		{"codex", codex, "sessions", 4, regexp.MustCompile("^sessions/[0-9]{4}/[0-9]{2}/[0-9]{2}/" + rollout)},
		{"codex", codex, "archived_sessions", 1, regexp.MustCompile("^archived_sessions/" + rollout)},
		{"antigravity", filepath.Join(home, ".gemini", "antigravity"), "conversations", 1, regexp.MustCompile("^conversations/(" + uuid + ")[.]pb$")},
	}
}

type item struct {
	src  source
	name string
	info fs.FileInfo
}

func scan(s source, cutoff time.Time, id string) ([]item, error) {
	if !filepath.IsAbs(s.base) {
		return nil, fmt.Errorf("expected absolute directory %q", s.base)
	}
	root, err := os.OpenRoot(s.base)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	prefix, depth := s.prefix, s.depth
	var out []item
	err = fs.WalkDir(root.FS(), prefix, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			if name == prefix && errors.Is(e, fs.ErrNotExist) {
				return nil
			}
			return e
		}
		if d.IsDir() {
			if strings.Count(name, "/") >= depth {
				return fs.SkipDir
			}
			return nil
		}
		m := s.pattern.FindStringSubmatch(name)
		if m == nil || (id != "" && id != m[1]) {
			return nil
		}
		if s.tool == "cursor" && filepath.Base(filepath.Dir(name)) != m[1] {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if info.Mode().IsRegular() && (cutoff.IsZero() || info.ModTime().Before(cutoff)) {
			out = append(out, item{s, name, info})
		}
		return nil
	})
	return out, err
}
func (i item) remove() error {
	r, e := os.OpenRoot(i.src.base)
	if e != nil {
		return e
	}
	defer r.Close()
	name := filepath.FromSlash(i.name)
	f, e := r.Lstat(name)
	if e != nil {
		return e
	}
	if !f.Mode().IsRegular() || !os.SameFile(f, i.info) || f.Size() != i.info.Size() || !f.ModTime().Equal(i.info.ModTime()) {
		return fmt.Errorf("file changed: %q", name)
	}
	return r.Remove(name)
}

func run() error {
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "AISweep - AI Session Sweeper\nUsage: aisweep [options]")
		flag.PrintDefaults()
	}
	tool := flag.String("tool", "all", "all, files (all file sources), claude, codex, antigravity, gemini, copilot, continue, pi, qwen, cursor, devin or opencode")
	days := flag.Int("days", 0, "minimum file age in days (0 includes all, positive values skip OpenCode and Devin)")
	id := flag.String("id", "", "exact session ID")
	apply := flag.Bool("delete", false, "permanently delete ALL sessions by default (OpenCode includes children)")
	flag.Parse()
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
	var cutoff time.Time
	if *days > 0 {
		cutoff = time.Now().Add(-time.Duration(*days) * 24 * time.Hour)
	}
	var plan []item
	known := false
	for _, s := range sources(home) {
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
		if *days > 0 {
			if *tool == "all" {
				continue
			}
			return fmt.Errorf("%s does not support -days", cli.name)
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
	fmt.Printf("%d CLI sessions, ", len(commands))
	var size int64
	for _, i := range plan {
		size += i.info.Size()
		fmt.Printf("%s %s %10d %q\n", i.src.tool, i.info.ModTime().Format(time.DateOnly), i.info.Size(), filepath.Join(i.src.base, i.name))
	}
	fmt.Printf("%d files, %.2f MiB\n", len(plan), float64(size)/(1<<20))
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
