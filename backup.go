package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var archivePattern = regexp.MustCompile("^aisweep-[0-9T-]+[.]zip$")

func vault(home string) string { return filepath.Join(home, ".aisweep", "backups") }
func archives(home string) ([]string, error) {
	names := []string{}
	list, e := os.ReadDir(vault(home))
	if errors.Is(e, fs.ErrNotExist) {
		return names, nil
	}
	if e != nil {
		return nil, e
	}
	for _, f := range list {
		if f.Type().IsRegular() && archivePattern.MatchString(f.Name()) {
			names = append(names, f.Name())
		}
	}
	return names, nil
}
func (i item) open() (*os.File, error) {
	r, e := os.OpenRoot(i.src.base)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	f, e := r.Open(filepath.FromSlash(i.name))
	if e != nil {
		return nil, e
	}
	st, e := f.Stat()
	if e != nil || !os.SameFile(st, i.info) || st.Size() != i.info.Size() || !st.ModTime().Equal(i.info.ModTime()) {
		f.Close()
		return nil, fmt.Errorf("file changed: %s", i.name)
	}
	return f, nil
}
func saveZip(home string, items []item) (string, error) {
	if len(items) == 0 {
		return "", errors.New("empty selection")
	}
	dir := vault(home)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	tmp, e := os.CreateTemp(dir, "aisweep-"+time.Now().Format("20060102T150405")+"-*.zip.part")
	if e != nil {
		return "", e
	}
	defer func() { tmp.Close(); os.Remove(tmp.Name()) }()
	w := zip.NewWriter(tmp)
	for _, i := range items {
		h := &zip.FileHeader{Name: i.src.tool + "/" + i.name, Method: zip.Deflate, Modified: i.info.ModTime()}
		dst, e := w.CreateHeader(h)
		if e != nil {
			return "", e
		}
		f, e := i.open()
		if e != nil {
			return "", e
		}
		n, e := io.Copy(dst, f)
		f.Close()
		if e != nil {
			return "", e
		}
		if n != i.info.Size() {
			return "", errors.New("file size changed")
		}
	}
	if e = w.Close(); e != nil {
		return "", e
	}
	if e = tmp.Sync(); e != nil {
		return "", e
	}
	if e = tmp.Close(); e != nil {
		return "", e
	}
	if e = verify(tmp.Name(), len(items)); e != nil {
		return "", e
	}
	final := strings.TrimSuffix(tmp.Name(), ".part")
	if e = os.Link(tmp.Name(), final); e != nil {
		return "", e
	}
	return filepath.Base(final), nil
}
func verify(name string, count int) error {
	z, e := zip.OpenReader(name)
	if e != nil {
		return e
	}
	defer z.Close()
	if len(z.File) != count {
		return errors.New("incomplete archive")
	}
	for _, entry := range z.File {
		r, e := entry.Open()
		if e != nil {
			return e
		}
		_, e = io.Copy(io.Discard, r)
		r.Close()
		if e != nil {
			return e
		}
	}
	return nil
}
func protect(home string, items []item, remove bool) (string, error) {
	if remove {
		for _, i := range items {
			if time.Since(i.info.ModTime()) < 10*time.Minute {
				return "", errors.New("recent file protected (10 min)")
			}
		}
	}
	name, e := saveZip(home, items)
	if e != nil {
		return "", e
	}
	if remove {
		for n, i := range items {
			if e = i.remove(); e != nil {
				return name, fmt.Errorf("%s: %d removed: %w", name, n, e)
			}
		}
	}
	return name, nil
}
func restoreZip(home, name string) error {
	if !archivePattern.MatchString(name) {
		return errors.New("invalid backup name")
	}
	z, e := zip.OpenReader(filepath.Join(vault(home), name))
	if e != nil {
		return e
	}
	defer z.Close()
	type target struct {
		base, path string
		entry      *zip.File
	}
	var targets []target
	for _, f := range z.File {
		tool, path, ok := strings.Cut(f.Name, "/")
		if !ok || !fs.ValidPath(path) || strings.ContainsAny(path, "\\:") || !f.Mode().IsRegular() {
			return errors.New("unsafe ZIP entry")
		}
		base := ""
		for _, s := range available(home, tool) {
			if s.tool == tool && s.pattern.MatchString(path) {
				base = s.base
				break
			}
		}
		if !filepath.IsAbs(base) || tool == "cursor" && filepath.Base(filepath.Dir(path)) != strings.TrimSuffix(filepath.Base(path), ".jsonl") {
			return errors.New("unknown backup source")
		}
		targets = append(targets, target{base, filepath.FromSlash(path), f})
	}
	for _, t := range targets {
		if e := os.MkdirAll(t.base, 0700); e != nil {
			return e
		}
		r, e := os.OpenRoot(t.base)
		if e != nil {
			return e
		}
		e = restoreEntry(r, t.path, t.entry)
		r.Close()
		if e != nil {
			return e
		}
	}
	return nil
}
func restoreEntry(r *os.Root, path string, f *zip.File) error {
	if e := r.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	src, e := f.Open()
	if e != nil {
		return e
	}
	defer src.Close()
	dst, e := r.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(e, fs.ErrExist) {
		info, err := r.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || uint64(info.Size()) != f.UncompressedSize64 {
			return fmt.Errorf("conflict: %s", path)
		}
		existing, err := r.Open(path)
		if err != nil {
			return err
		}
		defer existing.Close()
		current, expected := sha256.New(), sha256.New()
		if _, err := io.Copy(current, existing); err != nil {
			return err
		}
		_, err = io.Copy(expected, src)
		if err != nil {
			return err
		}
		if bytes.Equal(current.Sum(nil), expected.Sum(nil)) {
			return nil
		}
		return fmt.Errorf("conflict: %s", path)
	}
	if e != nil {
		return e
	}
	_, e = io.Copy(dst, src)
	closeErr := dst.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		r.Remove(path)
		return e
	}
	return r.Chtimes(path, time.Now(), f.Modified)
}
