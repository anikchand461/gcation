//go:build android

package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/app"
	"git.wow.st/gmp/jni"
)

// Installing an update on Android: the APK is downloaded from the G-CATION
// website into the app's cache, checked against version.json, and handed to
// Android's package installer, which asks the user to confirm the update.
// Android replaces the app in place and keeps its data. The installer only
// accepts an APK signed with the same key as the installed app, so release
// builds must always be signed with the same key.

func stageDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "gcation-update")
}

// CanInstall reports that this build can install its own updates.
func CanInstall() bool { return true }

// DownloadAndInstall downloads rel's APK from the website, verifies it, and
// opens Android's install screen.
func DownloadAndInstall(ctx context.Context, rel Release, progress func(done, total int64)) error {
	if rel.URL == "" {
		return errors.New("the website did not give an APK link")
	}
	stage := stageDir()
	if err := os.RemoveAll(stage); err != nil {
		return err
	}
	if err := os.MkdirAll(stage, 0o700); err != nil {
		return err
	}
	apk := filepath.Join(stage, "gcation.apk")
	if err := download(ctx, rel, apk, progress); err != nil {
		os.RemoveAll(stage)
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "version"), []byte(rel.Version), 0o600); err != nil {
		os.RemoveAll(stage)
		return err
	}
	return Install()
}

// Install opens Android's install screen for the downloaded update again, for
// example if the user closed it without installing.
func Install() error {
	apk := filepath.Join(stageDir(), "gcation.apk")
	if _, err := os.Stat(apk); err != nil {
		return errors.New("the update is not downloaded yet")
	}
	return jni.Do(jni.JVMFor(app.JavaVM()), func(env jni.Env) error {
		ctx := jni.Object(app.AppContext())
		cls, err := jni.LoadClass(env, jni.ClassLoaderFor(env, ctx), "in.gcation.app.Installer")
		if err != nil {
			return err
		}
		m := jni.GetStaticMethodID(env, cls, "install", "(Landroid/content/Context;Ljava/lang/String;)V")
		return jni.CallStaticVoidMethod(env, cls, m, jni.Value(ctx), jni.Value(jni.JavaString(env, apk)))
	})
}

// Staged returns the version downloaded and waiting to be installed.
func Staged() (string, bool) {
	b, err := os.ReadFile(filepath.Join(stageDir(), "version"))
	if err != nil {
		return "", false
	}
	v := strings.TrimSpace(string(b))
	if v == "" {
		return "", false
	}
	if _, err := os.Stat(filepath.Join(stageDir(), "gcation.apk")); err != nil {
		return "", false
	}
	return v, true
}

// ApplyStaged clears a downloaded APK once it is installed (this run is that
// version or newer) or is no longer newer than the running app.
func ApplyStaged() {
	if v, ok := Staged(); !ok || !Newer(v, Version) {
		_ = os.RemoveAll(stageDir())
	}
}
