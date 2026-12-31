package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWebPackages(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"package.json": `{"dependencies":{"a":"1"},"devDependencies":{"vite":"1","d":"1"}}`})
	if _, err := webPackages(dir); err == nil {
		t.Error("no node_modules, no error")
	}
	put(t, dir, map[string]string{
		"node_modules/a/package.json":                `{"version":"1.0","dependencies":{"b":"2","gone":"1"}}`,
		"node_modules/a/LICENSE":                     "MIT License",
		"node_modules/b/package.json":                `{"version":"1.0","license":"MIT","author":"A. Person"}`,
		"node_modules/a/node_modules/b/package.json": `{"version":"2.0","license":"ISC","author":{"name":"B. Person"}}`,
		"node_modules/d/package.json":                `{"version":"3.0","license":"MIT","dependencies":{"b":"1"}}`,
		"node_modules/vite/package.json":             `{"version":"9.0"}`,
	})
	list, err := webPackages(dir)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := write(&b, nil, list); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--- a 1.0 ---\n\nMIT License", "--- b 1.0 ---\n\nLicence: MIT. Author: A. Person", "--- b 2.0 ---\n\nLicence: ISC. Author: B. Person", "--- d 3.0 ---\n\nLicence: MIT\n"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("no %q in\n%s", want, b.String())
		}
	}
	if strings.Contains(b.String(), "vite") {
		t.Error("a build tool is listed")
	}
}

func TestRefusedLicences(t *testing.T) {
	for name, c := range map[string]struct {
		files map[string]string
		ok    bool
	}{
		"gpl file":     {map[string]string{"COPYING": "GNU GENERAL PUBLIC LICENSE\nVersion 3"}, false},
		"gpl by name":  {map[string]string{"package.json": `{"license":"GPL-3.0"}`}, false},
		"nothing said": {map[string]string{"readme.md": "hello"}, false},
		"mpl names it": {map[string]string{"LICENSE": "Mozilla Public License Version 2.0" + strings.Repeat(" ", 400) + "GNU General Public License"}, true},
	} {
		dir := t.TempDir()
		put(t, dir, c.files)
		if err := write(&bytes.Buffer{}, []part{{name, "1", dir}}); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestGoModules(t *testing.T) {
	t.Setenv("GOFLAGS", "-buildvcs=false") // the folder of tests may be inside a repository
	part := t.TempDir()
	put(t, part, map[string]string{"go.mod": "module example.test/part\n\ngo 1.27\n", "part.go": "package part\n", "LICENSE": "MIT License"})
	t.Chdir(t.TempDir())
	put(t, ".", map[string]string{"go.mod": "module example.test/tool\n\ngo 1.27\n\nrequire example.test/part v1.2.3\n\nreplace example.test/part => " + part + "\n",
		"main.go": "package main\n\nimport _ \"example.test/part\"\n\nfunc main() {}\n"})
	list, err := goModules(".")
	if err != nil {
		t.Fatal(err)
	}
	if err := write(&bytes.Buffer{}, list); err != nil {
		t.Error(err)
	}
	var names []string
	for _, p := range list {
		names = append(names, p.name)
	}
	if got := strings.Join(names, " "); !strings.Contains(got, "Go ") || !strings.Contains(got, "example.test/part") {
		t.Errorf("modules: %s", got)
	}
	if _, err := goModules("./none"); err == nil {
		t.Error("a package that is not there")
	}
}

// The whole text, for a repository with nothing but its notice and a program.
func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GOFLAGS", "-buildvcs=false") // the folder of tests may be inside a repository
	put(t, ".", map[string]string{"NOTICE": "tool\n", "go.mod": "module example.test/tool\n\ngo 1.27\n", "cmd/tool/main.go": "package main\n\nfunc main() {}\n",
		web + "/package.json": "{}", web + "/node_modules/.keep": ""})
	var b bytes.Buffer
	if err := run(&b, "./cmd/tool"); err != nil {
		t.Fatal(err)
	}
	if text := b.String(); !strings.HasPrefix(text, "tool\n") || !strings.Contains(text, "--- Go go") {
		t.Errorf("%.300s", text)
	}
}

// A program of the terminal, with no web interface and no notice of its own.
func TestRunWithoutWeb(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GOFLAGS", "-buildvcs=false") // the folder of tests may be inside a repository
	put(t, ".", map[string]string{"go.mod": "module example.test/tool\n\ngo 1.27\n", "main.go": "package main\n\nfunc main() {}\n"})
	var b bytes.Buffer
	if err := run(&b, "."); err != nil {
		t.Fatal(err)
	}
	if text := b.String(); !strings.HasPrefix(text, "Go modules\n") || strings.Contains(text, "Web interface") {
		t.Errorf("%.300s", text)
	}
	// A folder without its package.json is a mistake, not a program without one.
	put(t, ".", map[string]string{web + "/src/app.html": ""})
	if err := run(&b, "."); err == nil {
		t.Error("the packages of the interface are not known, and no error")
	}
}
