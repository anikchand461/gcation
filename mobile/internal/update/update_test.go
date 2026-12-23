package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"1.0.7.12", "1.0.6.11", true},
		{"1.0.6.12", "1.0.6.11", true},
		{"1.0.6.11", "1.0.6.11", false},
		{"1.0.6.9", "1.0.6.11", false},
		{"v2.0.0.1", "1.9.9.9", true},
		{"1.0.0.1", "1.0.0", true},
		{"", "1.0.0.1", false},
	}
	for _, c := range cases {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestLatestResolvesAPKFromWebsite(t *testing.T) {
	apk := []byte("new app bytes")
	sum := sha256.Sum256(apk)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/downloads/version.json" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"version": "9.9.9.9",
			"apk":     "gcation.apk",
			"size":    len(apk),
			"sha256":  hex.EncodeToString(sum[:]),
		})
	}))
	defer srv.Close()

	rel, err := Latest(context.Background(), srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	if rel.Version != "9.9.9.9" {
		t.Fatalf("version = %q", rel.Version)
	}
	if want := srv.URL + "/downloads/gcation.apk"; rel.URL != want {
		t.Fatalf("URL = %q, want %q", rel.URL, want)
	}
	if !Newer(rel.Version, "1.0.0.1") {
		t.Fatalf("%q should be newer than %q", rel.Version, "1.0.0.1")
	}
}

func TestDownloadVerifiesChecksumAndSize(t *testing.T) {
	apk := []byte("a fake apk file")
	sum := sha256.Sum256(apk)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(apk)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "app.apk")
	rel := Release{Version: "1.0.8.13", URL: srv.URL + "/app.apk", Size: int64(len(apk)), SHA256: hex.EncodeToString(sum[:])}
	var lastDone, lastTotal int64
	if err := download(context.Background(), rel, dest, func(done, total int64) {
		lastDone, lastTotal = done, total
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(apk) {
		t.Fatalf("downloaded %q, want %q", got, apk)
	}
	if lastDone != int64(len(apk)) || lastTotal != int64(len(apk)) {
		t.Fatalf("progress = %d/%d", lastDone, lastTotal)
	}

	bad := rel
	bad.SHA256 = "deadbeef"
	if err := download(context.Background(), bad, dest, nil); err == nil {
		t.Fatal("wrong checksum should fail")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("bad download should be removed, stat err = %v", err)
	}

	bad = rel
	bad.Size = int64(len(apk) + 1)
	if err := download(context.Background(), bad, dest, nil); err == nil {
		t.Fatal("wrong size should fail")
	}
}
