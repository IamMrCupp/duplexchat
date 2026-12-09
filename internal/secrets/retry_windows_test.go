package secrets

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// Another copy holding the file open for a moment, the way Windows sees it
// mid-rename (no sharing at all) or mid-read (no FILE_SHARE_DELETE, as Go
// opens files), delays the store instead of failing it. Issue #131.

func TestAReadWaitsOutAnotherCopysRename(t *testing.T) {
	file := tmp(t)
	s := New(file, Options{})
	if err := s.Set("twitch", obj("refreshToken", "r1")); err != nil {
		t.Fatal(err)
	}
	name, _ := syscall.UTF16PtrFromString(file)
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(file); err == nil {
		t.Fatal("the file wasn't locked: the test proves nothing")
	}
	go func() { time.Sleep(100 * time.Millisecond); syscall.CloseHandle(h) }()
	got := s.Get("twitch")
	if got == nil || s.Problem() != "" {
		t.Fatalf("got %v, problem %q", got, s.Problem())
	}
}

func TestARenameWaitsOutAnotherCopysRead(t *testing.T) {
	file := tmp(t)
	s := New(file, Options{})
	if err := s.Set("twitch", obj("refreshToken", "r1")); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	go func() { time.Sleep(100 * time.Millisecond); f.Close() }()
	if err := s.Set("twitch", obj("refreshToken", "r2")); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.Get("twitch").Get("refreshToken"); v != "r2" {
		t.Fatalf("got %v", v)
	}
}
