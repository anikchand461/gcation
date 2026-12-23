//go:build !android

package update

import (
	"context"
	"errors"
)

// CanInstall is false outside Android: the app links to the website download instead.
func CanInstall() bool { return false }

// DownloadAndInstall is only available on Android.
func DownloadAndInstall(context.Context, Release, func(done, total int64)) error {
	return errors.New("updates install on Android only")
}

// Install is only available on Android.
func Install() error { return errors.New("updates install on Android only") }

// Staged is always empty outside Android.
func Staged() (string, bool) { return "", false }

// ApplyStaged does nothing outside Android.
func ApplyStaged() {}
