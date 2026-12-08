package secrets

import (
	"sync"
	"testing"
)

// Throwaway stress for #131: two stores on one file, one writing, one reading.
func TestStress131(t *testing.T) {
	file := tmp(t)
	w := New(file, Options{})
	r := New(file, Options{})
	if err := w.Set("twitch", obj("refreshToken", "r0")); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var setErrs, getErrs int
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			if err := w.Set("twitch", obj("refreshToken", "r")); err != nil {
				setErrs++
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			if r.Get("twitch") == nil || r.Problem() != "" {
				getErrs++
			}
		}
	}()
	wg.Wait()
	t.Logf("set errors %d, get errors %d", setErrs, getErrs)
	if setErrs+getErrs > 0 {
		t.Fail()
	}
}
