// Package updater checks the public Volcengine TOS CDN release manifest
// (releases.json) for newer Windows 7 / 8 / 8.1 builds matching the running CPU
// architecture (windows7-x64 or windows7-x86).
package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/FoloToy/ai-passport-desktop/pkg/core"
	"github.com/FoloToy/ai-passport-desktop/pkg/settings"
)

// ManifestURL is the public Volcengine TOS CDN release manifest.
var ManifestURL = core.DefaultReleasesURL

// Result describes the outcome of checking releases.json for the Windows 7 client.
type Result struct {
	Available      bool
	CurrentVersion string
	LatestVersion  string
	Date           string
	SummaryZh      string
	SummaryEn      string
	NotesURL       string
	DownloadURL    string
	FileName       string
	FileSize       int64
	Platform       string
}

type manifest struct {
	Products map[string]struct {
		Releases []releaseEntry `json:"releases"`
	} `json:"products"`
}

type releaseEntry struct {
	Version string          `json:"version"`
	Date    string          `json:"date"`
	Summary json.RawMessage `json:"summary"`
	Notes   string          `json:"notes"`
	Files   []releaseFile   `json:"files"`
}

type releaseFile struct {
	Platform string `json:"platform"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	SHA256   string `json:"sha256"`
	URL      string `json:"url"`
}

// Check fetches ManifestURL and checks whether a newer Windows 7 release exists
// for the running edition ("windows7" or "windows7-global") and architecture.
func Check(ctx context.Context, currentVersion string) (Result, error) {
	product := "windows7"
	if settings.IsGlobalBuild() {
		product = "windows7-global"
	}
	return CheckForProduct(ctx, nil, ManifestURL, product, currentVersion, runtime.GOARCH)
}

// CheckFrom fetches releasesURL using hc and compares against currentVersion for goarch ("windows7" product).
func CheckFrom(ctx context.Context, hc *http.Client, releasesURL, currentVersion, goarch string) (Result, error) {
	return CheckForProduct(ctx, hc, releasesURL, "windows7", currentVersion, goarch)
}

// CheckForProduct fetches releasesURL using hc and compares against currentVersion for product and goarch.
func CheckForProduct(ctx context.Context, hc *http.Client, releasesURL, product, currentVersion, goarch string) (Result, error) {
	if hc == nil {
		hc = &http.Client{Timeout: 12 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesURL, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("User-Agent", "AI-Passport-Windows7/"+currentVersion)
	resp, err := hc.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("release check returned HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Result{}, err
	}
	return ParseForProduct(raw, product, currentVersion, goarch)
}

// Parse inspects releases.json bytes for the CN "windows7" product.
func Parse(raw []byte, currentVersion, goarch string) (Result, error) {
	return ParseForProduct(raw, "windows7", currentVersion, goarch)
}

// ParseForProduct inspects releases.json bytes for product ("windows7" or "windows7-global")
// and picks the highest version strictly newer than currentVersion that provides a ZIP for goarch.
func ParseForProduct(raw []byte, product, currentVersion, goarch string) (Result, error) {
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Result{}, fmt.Errorf("invalid releases.json: %w", err)
	}
	cur := core.NormalizeVersion(currentVersion)
	if cur == "" {
		cur = currentVersion
	}
	out := Result{CurrentVersion: cur}
	wantPlatform := platformForArch(goarch)
	if wantPlatform == "" {
		return out, nil
	}
	bestVer := ""
	for _, rel := range m.Products[product].Releases {
		ver := core.NormalizeVersion(rel.Version)
		if ver == "" || !core.IsNewerVersion(ver, currentVersion) {
			continue
		}
		file, ok := pickFile(rel.Files, wantPlatform)
		if !ok {
			continue
		}
		if bestVer == "" || core.IsNewerVersion(ver, bestVer) {
			bestVer = ver
			zh, en := parseSummary(rel.Summary)
			notes := ""
			if AllowedURL(rel.Notes) {
				notes = rel.Notes
			}
			out = Result{
				Available:      true,
				CurrentVersion: cur,
				LatestVersion:  ver,
				Date:           rel.Date,
				SummaryZh:      zh,
				SummaryEn:      en,
				NotesURL:       notes,
				DownloadURL:    file.URL,
				FileName:       file.Name,
				FileSize:       file.Size,
				Platform:       file.Platform,
			}
		}
	}
	return out, nil
}

// AllowedURL checks that u points to a trusted Windows 7 release download or notes page.
func AllowedURL(u string) bool {
	return strings.HasPrefix(u, "https://s.folotoy.cn/tools/ai-passport-desktop/") ||
		strings.HasPrefix(u, "https://github.com/FoloToy/ai-passport-desktop-windows7/releases/")
}

func platformForArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "windows7-x64"
	case "386":
		return "windows7-x86"
	default:
		return ""
	}
}

func pickFile(files []releaseFile, platform string) (releaseFile, bool) {
	for _, f := range files {
		if strings.EqualFold(f.Platform, platform) && AllowedURL(f.URL) {
			return f, true
		}
	}
	return releaseFile{}, false
}

func parseSummary(raw json.RawMessage) (zh, en string) {
	if len(raw) == 0 {
		return "", ""
	}
	var obj struct {
		Zh string `json:"zh"`
		En string `json:"en"`
	}
	if json.Unmarshal(raw, &obj) == nil && (obj.Zh != "" || obj.En != "") {
		return strings.TrimSpace(obj.Zh), strings.TrimSpace(obj.En)
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		s = strings.TrimSpace(s)
		return s, s
	}
	return "", ""
}
