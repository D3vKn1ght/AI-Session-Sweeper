package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanup(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("COPILOT_HOME", "")
	const id = "12345678-aaaa-bbbb-cccc-123456789012"
	const file = "rollout-2025-01-02T12-34-56-" + id + ".jsonl"
	now := time.Now()
	for n, s := range sources(home) {
		path := filepath.Join(s.base, []string{"tmp/demo/chats/session-2025-09-18T02-45-3b44bc68.json", "session-state/" + id + "/events.jsonl", "sessions/" + id + ".json", "sessions/demo/2025-09-18T02-45-12-000Z_" + id + ".jsonl", "projects/demo/chats/archive/" + id + ".jsonl", "projects/demo/agent-transcripts/" + id + "/" + id + ".jsonl", "projects/demo/" + id + ".jsonl", "sessions/2025/01/02/" + file, "archived_sessions/" + file, "conversations/" + id + ".pb"}[n])
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			t.Fatal(e)
		}
		for _, p := range []string{path, path + ".bak"} {
			if e := os.WriteFile(p, []byte("original"), 0600); e != nil {
				t.Fatal(e)
			}
		}
		check := func(cut time.Time, key string, want int) []item {
			t.Helper()
			a, e := scan(s, cut, key)
			if e != nil || len(a) != want {
				t.Fatalf("%s got %d: %v", s.tool, len(a), e)
			}
			return a
		}
		check(time.Time{}, "", 1)
		check(now.Add(-time.Hour), "", 0)
		future := now.Add(time.Hour)
		check(future, "other", 0)
		key := id
		if s.tool == "gemini" {
			key = "3b44bc68"
		}
		a := check(future, key, 1)
		if e := os.WriteFile(path, []byte("changed"), 0600); e != nil {
			t.Fatal(e)
		}
		if a[0].remove() == nil {
			t.Fatal("deleted modified file")
		}
		if e := check(future, "", 1)[0].remove(); e != nil {
			t.Fatal(e)
		}
		if _, e := os.Stat(path + ".bak"); e != nil {
			t.Fatal(e)
		}
		check(future, "", 0)
	}
}

func TestCliPlans(t *testing.T) {
	for _, c := range clients {
		data := []byte(`{"sessions":[{"session_id":"ses_one"},{"id":"ses_two"},{"id":"ses_one"}]}`)
		jobs, e := c.plan("test", data, "")
		if e != nil || len(jobs) != 2 {
			t.Fatalf("%s %v %v", c.name, jobs, e)
		}
		jobs, e = c.plan("test", data, "ses_two")
		if e != nil || len(jobs) != 1 {
			t.Fatal(jobs, e)
		}
		got := jobs[0].args
		if c.name == "devin" && (got[0] != "rm" || got[1] != "ses_two" || got[2] != "--force") {
			t.Fatal(got)
		}
		if c.name == "opencode" && (got[0] != "session" || got[1] != "delete" || got[2] != "ses_two") {
			t.Fatal(got)
		}
		for _, bad := range []string{`[{"id":"--all"}]`, `[{}]`, `{}`, `null`} {
			if _, e := c.plan("test", []byte(bad), ""); e == nil {
				t.Fatal(bad)
			}
		}
	}
}
