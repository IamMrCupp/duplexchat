//go:build !windows

package secrets

// retryBusy runs f once: elsewhere a rename never blocks a reader or the
// other way round.
func retryBusy(f func() error) error { return f() }
