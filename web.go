package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"time"
)

//go:embed ui
var assets embed.FS

type request struct {
	Action   string
	Extra    bool
	Revision int
	Index    *int
	Indices  []int
	Name, ID string
}

func webHandler(app *App, host, key string) http.Handler {
	root, _ := fs.Sub(assets, "ui")
	static := http.FileServer(http.FS(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		if r.Host != host {
			http.Error(w, "Invalid host", 403)
			return
		}
		if r.Method == "GET" && (r.URL.Path == "/" || r.URL.Path == "/app.js" || r.URL.Path == "/style.css") {
			static.ServeHTTP(w, r)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/api" || r.Header.Get("Origin") != "http://"+host || r.Header.Get("Authorization") != "Bearer "+key || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Access denied", 403)
			return
		}
		var q request
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&q) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Invalid request", 400)
			return
		}
		var value any
		var err error
		index := -1
		if q.Index != nil {
			index = *q.Index
		}
		switch q.Action {
		case "Scan":
			value = app.Scan(q.Extra)
		case "Apply":
			value, err = app.Apply(q.Revision, q.Indices, q.Name)
		case "Preview":
			value, err = app.Preview(q.Revision, index)
		case "Restore":
			err = app.Restore(q.Name)
		case "External":
			err = app.External(q.Revision, index, q.ID)
		default:
			err = errors.New("unknown action")
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		h.Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(value)
	})
}
func serveWeb(home string, launch bool) error {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	host := l.Addr().String()
	key := rand.Text() + rand.Text()
	srv := http.Server{Handler: webHandler(&App{home: home}, host, key), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	link := "http://" + host + "/#" + key
	fmt.Println("AISweep · private local URL · Ctrl+C to stop")
	fmt.Println(link)
	if launch {
		cmd := exec.Command("xdg-open", link)
		if runtime.GOOS == "windows" {
			cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link)
		}
		go cmd.Run()
	}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	done := make(chan struct{})
	go func() { <-stop.Done(); srv.Shutdown(context.Background()); close(done) }()
	err = srv.Serve(l)
	if errors.Is(err, http.ErrServerClosed) {
		<-done
		return nil
	}
	return err
}
