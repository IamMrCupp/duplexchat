package themes

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"
)

var presets = fstest.MapFS{
	"overlay/minimal.css":       {Data: []byte("minimal")},
	"overlay/high-contrast.css": {Data: []byte("hc")},
	"overlay/notes.txt":         {Data: []byte("not a theme")},
	"dock/light.css":            {Data: []byte("light")},
}

func userDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestListDefaultFirstThenByName(t *testing.T) {
	dir := userDir(t, map[string]string{
		"overlay/Brand.css":   "brand",
		"overlay/minimal.css": "my minimal", // replaces the preset
		"overlay/default.css": "ignored: default is the built-in look",
		"overlay/UPPER.CSS":   "ignored: only .css",
		"overlay/.hidden.css": "ignored: not a name",
		"dock/zed.css":        "zed",
	})
	c := Catalog{Builtin: presets, Dir: dir}
	want := []Choice{{"default", false}, {"Brand", true}, {"high-contrast", false}, {"minimal", true}}
	if got := c.List("overlay"); !reflect.DeepEqual(got, want) {
		t.Errorf("overlay = %v, want %v", got, want)
	}
	want = []Choice{{"default", false}, {"light", false}, {"zed", true}}
	if got := c.List("dock"); !reflect.DeepEqual(got, want) {
		t.Errorf("dock = %v, want %v", got, want)
	}
	if got := c.List("panel"); !reflect.DeepEqual(got, []Choice{{"default", false}}) {
		t.Errorf("unknown kind = %v", got)
	}
	if got := (Catalog{}).List("overlay"); !reflect.DeepEqual(got, []Choice{{"default", false}}) {
		t.Errorf("no sources = %v", got)
	}
}

func TestReadUserFileWinsOverPreset(t *testing.T) {
	c := Catalog{Builtin: presets, Dir: userDir(t, map[string]string{"overlay/minimal.css": "mine"})}
	for _, tc := range []struct {
		kind, name, body string
		ok               bool
	}{
		{"overlay", "minimal", "mine", true},
		{"overlay", "high-contrast", "hc", true},
		{"overlay", "default", "", true},
		{"dock", "light", "light", true},
		{"dock", "minimal", "", false}, // overlay themes aren't dock themes
		{"overlay", "nope", "", false},
		{"panel", "minimal", "", false},
		{"overlay", "../dock/light", "", false},
		{"overlay", "a/b", "", false},
		{"overlay", `a\b`, "", false},
		{"overlay", "", "", false},
	} {
		b, ok := c.Read(tc.kind, tc.name)
		if ok != tc.ok || string(b) != tc.body {
			t.Errorf("Read(%q, %q) = %q, %v; want %q, %v", tc.kind, tc.name, b, ok, tc.body, tc.ok)
		}
		if c.Has(tc.kind, tc.name) != tc.ok {
			t.Errorf("Has(%q, %q) != %v", tc.kind, tc.name, tc.ok)
		}
	}
}
