package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestWeb(t *testing.T) {
	a, path := fixture(t)
	host := "127.0.0.1:8888"
	h := webHandler(a, host, "secret")
	post := func(host, origin, key, body string, want int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "http://"+host+"/api", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	origin := "http://" + host
	const query = `{"Action":"Scan"}`
	post(host, origin, "", query, 403)
	post(host, "http://example.com", "secret", query, 403)
	post("example.com", origin, "secret", query, 403)
	var s Inventory
	if json.Unmarshal([]byte(post(host, origin, "secret", query, 200)), &s) != nil || len(s.Rows) != 1 {
		t.Fatal(s)
	}
	post(host, origin, "secret", `{"Action":"Apply","Revision":0,"Indices":[0],"Name":"delete"}`, 400)
	if _, e := os.Stat(path); e != nil {
		t.Fatal(e)
	}
}
func TestChangedAndCorrupt(t *testing.T) {
	a, path := fixture(t)
	s := a.Scan(false)
	if e := os.WriteFile(path, []byte("new size"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := a.Apply(s.Revision, []int{0}, "backup"); e == nil {
		t.Fatal("changed file")
	}
	s = a.Scan(false)
	name, e := a.Apply(s.Revision, []int{0}, "backup")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Truncate(s.Vault+"/"+name, 8); e != nil {
		t.Fatal(e)
	}
	if a.Restore(name) == nil {
		t.Fatal("corrupt backup")
	}
}
