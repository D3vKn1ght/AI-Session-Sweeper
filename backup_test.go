package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T) (*App, string) {
	home := t.TempDir()
	for _, key := range []string{"CLAUDE_CONFIG_DIR", "CODEX_HOME", "COPILOT_HOME", "PI_CODING_AGENT_DIR", "PATH", "APPDATA", "XDG_CONFIG_HOME"} {
		t.Setenv(key, "")
	}
	path := filepath.Join(home, ".claude", "projects", "demo", "12345678-aaaa-bbbb-cccc-123456789012.jsonl")
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte("sample"), 0600); e != nil {
		t.Fatal(e)
	}
	return &App{home: home}, path
}
func TestAppRoundTrip(t *testing.T) {
	a, path := fixture(t)
	s := a.Scan(false)
	if len(s.Rows) != 1 || !s.Rows[0].Recent {
		t.Fatal(s)
	}
	if _, e := a.Apply(s.Revision, []int{0}, "delete"); e == nil {
		t.Fatal("recent deletion")
	}
	old := time.Now().Add(-time.Hour)
	if e := os.Chtimes(path, old, old); e != nil {
		t.Fatal(e)
	}
	s = a.Scan(false)
	if _, e := a.Apply(s.Revision-1, []int{0}, "delete"); e == nil {
		t.Fatal("stale deletion")
	}
	if data, e := a.Preview(s.Revision, 0); e != nil || data != "sample" {
		t.Fatal(data, e)
	}
	name, e := a.Apply(s.Revision, []int{0}, "delete")
	if e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if e = a.Restore(name); e != nil {
		t.Fatal(e)
	}
	if data, e := os.ReadFile(path); e != nil || string(data) != "sample" {
		t.Fatal(e)
	}
	if e = a.Restore(name); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, []byte("new"), 0600); e != nil {
		t.Fatal(e)
	}
	if a.Restore(name) == nil {
		t.Fatal("conflict ignored")
	}
	if data, _ := os.ReadFile(path); string(data) != "new" {
		t.Fatal("overwrite")
	}
}
func TestRejectTraversal(t *testing.T) {
	a, _ := fixture(t)
	if e := os.MkdirAll(vault(a.home), 0700); e != nil {
		t.Fatal(e)
	}
	name := "aisweep-123.zip"
	f, e := os.Create(filepath.Join(vault(a.home), name))
	if e != nil {
		t.Fatal(e)
	}
	w := zip.NewWriter(f)
	if _, e = w.Create("claude/../../test"); e != nil {
		t.Fatal(e)
	}
	w.Close()
	f.Close()
	if a.Restore(name) == nil || a.Restore("../"+name) == nil {
		t.Fatal("unsafe path")
	}
}
func TestExtras(t *testing.T) {
	a, _ := fixture(t)
	for _, s := range extra(a.home) {
		id := "12345678-aaaa-bbbb-cccc-123456789012"
		rel := map[string]string{"tasks": "tasks/" + id + "/api_conversation_history.json", "workspaceStorage": "workspaceStorage/1234567890abcdef1234567890abcdef/chatSessions/" + id + ".jsonl", "agents": "agents/main/sessions/" + id + ".jsonl", "sessions": "sessions/demo/" + id + ".jsonl", "debug": "debug/" + id + ".txt", "log": "log/codex-tui.log", "paste-cache": "paste-cache/0123456789abcdef.txt"}[s.prefix]
		path := filepath.Join(s.base, rel)
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(path, []byte("data"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if n := len(a.Scan(true).Rows); n != 13 {
		t.Fatal(n)
	}
	if n := len(a.Scan(false).Rows); n != 1 {
		t.Fatal(n)
	}
}

func TestPurge(t *testing.T) {
	a, path := fixture(t)
	s := a.Scan(false)
	if _, e := a.Apply(s.Revision, []int{0}, "purge"); e == nil {
		t.Fatal("recent deletion")
	}
	old := time.Now().Add(-time.Hour)
	if e := os.Chtimes(path, old, old); e != nil {
		t.Fatal(e)
	}
	s = a.Scan(false)
	if _, e := a.Apply(s.Revision, []int{0}, "purge"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("file still exists")
	}
	if _, e := os.Stat(vault(a.home)); !os.IsNotExist(e) {
		t.Fatal("unexpected vault")
	}
}
