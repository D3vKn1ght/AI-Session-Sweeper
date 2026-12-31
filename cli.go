package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"time"
)

type client struct {
	name  string
	args  []string
	valid *regexp.Regexp
}

var clients = []client{
	{"opencode", []string{"session", "list", "--format", "json"}, regexp.MustCompile("^ses_[a-zA-Z0-9_-]+$")},
	{"devin", []string{"list", "--format", "json"}, regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]{0,127}$")},
}

type deletion struct {
	row  Row
	exe  string
	args []string
}

func (d deletion) run() error {
	cmd := exec.Command(d.exe, d.args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %v: %w", d.exe, d.args, err)
	}
	return nil
}

type session struct {
	ID, Title, Name, Directory, Cwd string
	SessionID                       string `json:"session_id"`
	CamelID                         string `json:"sessionId"`
}

func (c client) plan(exe string, data []byte, id string) ([]deletion, error) {
	var rows []session
	if err := json.Unmarshal(data, &rows); err != nil {
		var obj struct{ Sessions []session }
		if e := json.Unmarshal(data, &obj); e != nil {
			return nil, err
		}
		rows = obj.Sessions
	}
	if rows == nil {
		return nil, errors.New("unexpected session list format")
	}
	var jobs []deletion
	seen := map[string]bool{}
	for _, r := range rows {
		key := r.ID
		if key == "" {
			key = r.SessionID
		}
		if key == "" {
			key = r.CamelID
		}
		if !c.valid.MatchString(key) {
			return nil, errors.New("unexpected session ID")
		}
		if seen[key] || id != "" && key != id {
			continue
		}
		seen[key] = true
		if r.Title == "" {
			r.Title = r.Name
		}
		if r.Directory == "" {
			r.Directory = r.Cwd
		}

		args := []string{"session", "delete", key}
		if c.name == "devin" {
			args = []string{"rm", key, "--force"}
		}
		jobs = append(jobs, deletion{Row{Tool: c.name, ID: key, Title: r.Title, Path: r.Directory, External: true}, exe, args})
	}
	return jobs, nil
}
func (c client) list(id string, optional bool) ([]deletion, error) {
	if id != "" && !c.valid.MatchString(id) {
		if optional {
			return nil, nil
		}
		return nil, errors.New("invalid session ID")
	}
	exe, err := exec.LookPath(c.name)
	if err != nil {
		if optional {
			fmt.Fprintln(os.Stderr, "Skipping", err)
			return nil, nil
		}
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, c.args...)
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	jobs, err := c.plan(exe, data, id)
	if err == nil && !optional && id != "" && len(jobs) == 0 {
		return nil, errors.New("session missing from list")
	}
	return jobs, err
}
