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

func TestSave(t *testing.T) {
	dir := userDir(t, map[string]string{"overlay/minimal.css": "mine", "overlay/Brand.css": "brand"})
	c := Catalog{Builtin: presets, Dir: dir}
	for _, tc := range []struct {
		kind, name string
		want       error
	}{
		{"overlay", "Neon", nil},
		{"overlay", "Neon", nil},    // again: replaces it
		{"overlay", "minimal", nil}, // the user's own copy of a preset
		{"overlay", "Brand", nil},
		{"overlay", "brand", ErrTaken}, // the same file on macOS and Windows
		{"overlay", "high-contrast", ErrPreset},
		{"dock", "light", ErrPreset},
		{"overlay", "default", ErrName},
		{"overlay", "Default", ErrName},
		{"overlay", "../x", ErrName},
		{"overlay", "a/b", ErrName},
		{"panel", "x", ErrName},
	} {
		if err := c.Save(tc.kind, tc.name, []byte("/* "+tc.name+" */")); err != tc.want {
			t.Errorf("Save(%q, %q) = %v, want %v", tc.kind, tc.name, err, tc.want)
		}
	}
	if b, ok := c.Read("overlay", "Neon"); !ok || string(b) != "/* Neon */" {
		t.Errorf("Neon = %q, %v", b, ok)
	}
	if b, _ := c.Read("overlay", "minimal"); string(b) != "/* minimal */" {
		t.Errorf("minimal = %q", b)
	}
	if err := c.Save("dock", "Fresh", []byte("x")); err != nil {
		t.Errorf("a kind with no folder yet: %v", err)
	}
	if err := c.Save("overlay", "Big", make([]byte, MaxSize+1)); err != ErrTooBig {
		t.Errorf("too big = %v", err)
	}
	if err := (Catalog{}).Save("overlay", "x", nil); err != ErrNoFolder {
		t.Errorf("no folder = %v", err)
	}
	left, _ := filepath.Glob(filepath.Join(dir, "*", ".save-*"))
	if len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
}
