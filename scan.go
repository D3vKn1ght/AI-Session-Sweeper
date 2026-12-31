package main

import (
	"errors"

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
	if err := r.Remove(name); err != nil {
		return fmt.Errorf("%s: %w", filepath.Join(i.src.base, name), err)
	}
	return nil
}
