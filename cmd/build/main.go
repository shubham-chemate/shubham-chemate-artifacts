package main

import (
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type WorkEntry struct {
	Org         string
	Problem     string
	Subproblems []string
	Duration    string
	Tech        []string
}

type ProjectEntry struct {
	Name  string
	Blurb string
	Link  string
	Tech  []string
}

type OssEntry struct {
	Project      string
	Contribution string
	Link         string
	Date         string
}

type WriteupEntry struct {
	Title   string
	Summary string
	Link    string
	Date    string
}

type PageData struct {
	Section string
	Title   string
	Entries any
}

type page struct {
	section      string
	title        string
	entries      any
	entriesFile  string
	output       string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
}

func run() error {
	var work []WorkEntry
	var projects []ProjectEntry
	var oss []OssEntry
	var writeups []WriteupEntry

	if err := loadYAML("content/work.yml", &work); err != nil {
		return err
	}
	if err := loadYAML("content/projects.yml", &projects); err != nil {
		return err
	}
	if err := loadYAML("content/oss.yml", &oss); err != nil {
		return err
	}
	if err := loadYAML("content/writeups.yml", &writeups); err != nil {
		return err
	}

	if err := os.MkdirAll("dist", 0o755); err != nil {
		return err
	}

	pages := []page{
		{"work", "Shubham Chemate", work, "entries_work.html", "index.html"},
		{"projects", "Projects — Shubham Chemate", projects, "entries_projects.html", "projects.html"},
		{"oss", "Open Source — Shubham Chemate", oss, "entries_oss.html", "oss.html"},
		{"writeups", "Writeups — Shubham Chemate", writeups, "entries_writeups.html", "writeups.html"},
	}

	funcs := template.FuncMap{
		"join": strings.Join,
	}

	for _, p := range pages {
		t, err := template.New(p.section).Funcs(funcs).ParseFiles(
			"templates/layout.html",
			filepath.Join("templates", p.entriesFile),
		)
		if err != nil {
			return fmt.Errorf("parse %s: %w", p.entriesFile, err)
		}
		out, err := os.Create(filepath.Join("dist", p.output))
		if err != nil {
			return err
		}
		data := PageData{Section: p.section, Title: p.title, Entries: p.entries}
		if err := t.ExecuteTemplate(out, "layout", data); err != nil {
			out.Close()
			return fmt.Errorf("execute %s: %w", p.output, err)
		}
		if err := out.Close(); err != nil {
			return err
		}
		fmt.Println("wrote dist/" + p.output)
	}

	if err := copyDir("static", "dist"); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}

	return nil
}

func loadYAML(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, out); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if err := copyFile(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
		fmt.Println("copied " + filepath.Join(dst, e.Name()))
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
