package main

// The setup page sends people to docs/SETUP-SENDING.md on GitHub, and the
// docs link to each other. A renamed or missing file breaks those links only
// after main moves, so check them here: every link to a file in this repo,
// absolute or relative, names a file that exists.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	repoBlob = regexp.MustCompile(`https://github\.com/IamMrCupp/duplexchat/blob/main/([^"'\s)#?]+)`)
	mdLink   = regexp.MustCompile(`\]\(([^)\s]+)\)`)
)

func TestLinksToRepoFilesExist(t *testing.T) {
	var files []string
	for _, glob := range []string{"public/*.html", "*.md", "docs/*.md"} {
		m, err := filepath.Glob(glob)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	exists := func(from, path string) {
		t.Helper()
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s links to %s, which doesn't exist", from, path)
		}
	}
	checked := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range repoBlob.FindAllStringSubmatch(string(b), -1) {
			exists(f, filepath.FromSlash(m[1]))
			checked++
		}
		if !strings.HasSuffix(f, ".md") {
			continue
		}
		for _, m := range mdLink.FindAllStringSubmatch(string(b), -1) {
			target, _, _ := strings.Cut(m[1], "#")
			if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			exists(f, filepath.Join(filepath.Dir(f), filepath.FromSlash(target)))
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("found no links to check; the patterns are wrong")
	}
}

// The setup page's "Steps:" link is the guide in this repo, not the fork's.
func TestSetupPageLinksToThisRepositorysGuide(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("public", "setup.html"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "https://github.com/IamMrCupp/duplexchat/blob/main/docs/SETUP-SENDING.md"
	if !strings.Contains(string(b), `href="`+want+`"`) {
		t.Errorf("setup.html doesn't link to %s", want)
	}
}

var (
	readmeParam = regexp.MustCompile("(?m)^\\| `([a-z]+)=")
	pageParam   = regexp.MustCompile(`q\.get\('([a-z]+)'\)`)
)

// The README's overlay parameter table lists exactly the parameters the
// overlay reads: none missing, none made up.
func TestReadmeOverlayParametersMatchTheOverlay(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(readme)
	start := strings.Index(s, "## Overlay parameters")
	if start < 0 {
		t.Fatal(`README has no "## Overlay parameters" section`)
	}
	section := s[start+1:]
	if end := strings.Index(section, "\n## "); end >= 0 {
		section = section[:end]
	}
	documented := map[string]bool{}
	for _, m := range readmeParam.FindAllStringSubmatch(section, -1) {
		documented[m[1]] = true
	}
	read := map[string]bool{}
	for _, f := range []string{"overlay.html", "overlay-options.js", "viewer-bar.js"} {
		b, err := os.ReadFile(filepath.Join("public", f))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range pageParam.FindAllStringSubmatch(string(b), -1) {
			read[m[1]] = true
		}
	}
	if len(read) < 10 {
		t.Fatalf("found only %d parameters in the overlay — is the pattern still right?", len(read))
	}
	for p := range read {
		if !documented[p] {
			t.Errorf("the overlay reads ?%s=, but the README's table doesn't list it", p)
		}
	}
	for p := range documented {
		if !read[p] {
			t.Errorf("the README lists ?%s=, but the overlay doesn't read it", p)
		}
	}
}
