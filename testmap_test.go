package main

// docs/TEST-MAP.md maps every test in multichat's suite to its port (#18).
// This keeps the map honest: all 170 cases are there, numbered in order per
// file, and every test it names still exists. Rename a test and this fails
// until the map follows.

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	mapSection = regexp.MustCompile(`^## ([a-z-]+\.test\.js) \((\d+)\)$`)
	mapRow     = regexp.MustCompile(`^\| (\d+) \| `)
	mapPort    = regexp.MustCompile("`([^`]+)`")
	unescaped  = regexp.MustCompile(`([^\\])\| `)
)

func TestTestMap(t *testing.T) {
	b, err := os.ReadFile("docs/TEST-MAP.md")
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{} // test file → contents, read once
	read := func(path string) (string, bool) {
		if s, ok := sources[path]; ok {
			return s, true
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return "", false
		}
		sources[path] = string(b)
		return sources[path], true
	}

	var file string
	var want, got, total, files int
	closeSection := func() {
		if file != "" && got != want {
			t.Errorf("%s: heading says %d cases, %d rows", file, want, got)
		}
	}
	for _, line := range strings.Split(string(b), "\n") {
		if m := mapSection.FindStringSubmatch(line); m != nil {
			closeSection()
			file, got, files = m[1], 0, files+1
			want, _ = strconv.Atoi(m[2])
			continue
		}
		m := mapRow.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if file == "" {
			t.Fatalf("a row before any section: %s", line)
		}
		got++
		total++
		if n, _ := strconv.Atoi(m[1]); n != got {
			t.Errorf("%s: row %d is numbered %d", file, got, n)
		}
		// | n | name | ports | [note |] — the name may hold an escaped \|
		cols := strings.Split(unescaped.ReplaceAllString(line[len(m[0]):], "$1\x00"), "\x00")
		if len(cols) < 2 {
			t.Errorf("%s %d: can't read the row", file, got)
			continue
		}
		name := strings.TrimSpace(strings.ReplaceAll(cols[0], `\|`, "|"))
		ports := mapPort.FindAllStringSubmatch(cols[1], -1)
		if len(ports) == 0 {
			t.Errorf("%s %d (%s): no port listed", file, got, name)
		}
		for _, p := range ports {
			ref := p[1]
			if strings.HasSuffix(ref, ".js") {
				// a browser test copied verbatim: the case is there by name
				src, ok := read(ref)
				if !ok {
					t.Errorf("%s %d: %s doesn't exist", file, got, ref)
				} else if !strings.Contains(src, name) && !strings.Contains(src, strings.ReplaceAll(name, "'", `\'`)) {
					t.Errorf("%s %d: %s has no case %q", file, got, ref, name)
				}
				continue
			}
			path, fn, ok := strings.Cut(ref, ":")
			if !ok {
				t.Errorf("%s %d: %q isn't path:Test", file, got, ref)
				continue
			}
			fn, _, _ = strings.Cut(fn, "/") // a subtest lives in its parent
			src, ok := read(path)
			if !ok {
				t.Errorf("%s %d: %s doesn't exist", file, got, path)
			} else if !strings.Contains(src, fmt.Sprintf("\nfunc %s(t *testing.T)", fn)) {
				t.Errorf("%s %d: %s has no %s", file, got, path, fn)
			}
		}
	}
	closeSection()
	if files != 15 || total != 170 {
		t.Errorf("%d files and %d cases, want multichat's 15 and 170", files, total)
	}
}
