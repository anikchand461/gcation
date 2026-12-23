// Package update checks the G-CATION website for a newer Android app and downloads
// its APK from the website's downloads folder (never from GitHub).
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Version is this build's version. Release builds set it with
// -ldflags "-X gcation/mobile/internal/update.Version=$VERSION" (see build.sh).
var Version = "1.0.7.12"

// Release is the newest app published on the website (downloads/version.json).
type Release struct {
	Version string `json:"version"`
	APK     string `json:"apk"`    // file name under downloads/
	URL     string `json:"-"`      // resolved download link
	Size    int64  `json:"size"`   // bytes, when known
	SHA256  string `json:"sha256"` // hex digest, when known
}

// Latest reads the website's downloads/version.json.
func Latest(ctx context.Context, web string) (Release, error) {
	web = strings.TrimRight(strings.TrimSpace(web), "/")
	if web == "" {
		return Release{}, errors.New("no website address")
	}
	metaURL := web + "/downloads/version.json"
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, metaURL, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("User-Agent", "G-CATION-app")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("website said %s", resp.Status)
	}
	var rel Release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&rel); err != nil {
		return Release{}, errors.New("the website sent an invalid update file")
	}
	rel.Version = strings.TrimSpace(rel.Version)
	if rel.Version == "" {
		return Release{}, errors.New("the website did not give a version")
	}
	rel.APK = strings.TrimSpace(rel.APK)
	if rel.APK == "" {
		rel.APK = "gcation.apk"
	}
	base, err := url.Parse(web + "/downloads/")
	if err != nil {
		return Release{}, err
	}
	ref, err := url.Parse(rel.APK)
	if err != nil {
		return Release{}, err
	}
	rel.URL = base.ResolveReference(ref).String()
	return rel, nil
}

// Newer reports whether version a is newer than b ("1.0.7.12" > "1.0.6.11").
// Parts that aren't numbers count as 0.
func Newer(a, b string) bool {
	pa, pb := parts(a), parts(b)
	for i := range max(len(pa), len(pb)) {
		x, y := at(pa, i), at(pb, i)
		if x != y {
			return x > y
		}
	}
	return false
}

func parts(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v = v[:i]
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, _ := strconv.Atoi(p)
		out = append(out, n)
	}
	return out
}

func at(p []int, i int) int {
	if i < len(p) {
		return p[i]
	}
	return 0
}

// download fetches rel's APK to dest, checking the size and SHA-256 from version.json
// when given, and reports bytes received through progress.
func download(ctx context.Context, rel Release, dest string, progress func(done, total int64)) error {
	if rel.URL == "" {
		return errors.New("the website did not give an APK link")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "G-CATION-app")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("website said %s", resp.Status)
	}
	total := resp.ContentLength
	if total <= 0 {
		total = rel.Size
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	hash := sha256.New()
	buf := make([]byte, 64*1024)
	var done int64
	lastReport := time.Time{}
	report := func(force bool) {
		if progress == nil {
			return
		}
		if force || time.Since(lastReport) >= 150*time.Millisecond {
			lastReport = time.Now()
			progress(done, total)
		}
	}
	report(true)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				os.Remove(dest)
				return werr
			}
			hash.Write(buf[:n])
			done += int64(n)
			report(false)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			os.Remove(dest)
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(dest)
		return err
	}
	report(true)
	if rel.Size > 0 && done != rel.Size {
		os.Remove(dest)
		return errors.New("the downloaded update is the wrong size")
	}
	want := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(rel.SHA256), "sha256:"))
	if want != "" {
		got := hex.EncodeToString(hash.Sum(nil))
		if !strings.EqualFold(got, want) {
			os.Remove(dest)
			return errors.New("the downloaded update did not match its checksum")
		}
	}
	return nil
}
