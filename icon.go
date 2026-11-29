package main

// The Windows executable carries multichat's icon (assets/icon.ico, which
// multichat's build sets with rcedit). It comes from the
// rsrc_windows_*.syso files beside this one: go build links them into
// Windows builds and ignores them everywhere else. They hold the icon and
// nothing more (no manifest, no version info), as multichat's exe does.
// After changing the icon, run go generate and commit the result. CI fails
// when the committed files don't match.

//go:generate go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64,arm64 --manifest none --icon assets/icon.ico
