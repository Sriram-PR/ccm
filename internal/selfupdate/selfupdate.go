package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const releaseURL = "https://api.github.com/repos/Sriram-PR/ccm/releases/latest"

// Release represents a GitHub release.
type Release struct {
	TagName string  `json:"tag_name"`
	Assets  []Asset `json:"assets"`
}

// Version returns the tag without the "v" prefix.
func (r Release) Version() string {
	return strings.TrimPrefix(r.TagName, "v")
}

// Asset represents a downloadable release asset.
type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// LatestRelease queries GitHub for the latest release.
func LatestRelease() (*Release, error) {
	req, err := http.NewRequest("GET", releaseURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching latest release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("parsing release JSON: %w", err)
	}
	return &release, nil
}

// NeedsUpdate returns true if the latest version is newer than current.
// Always returns true for development builds ("dev").
func NeedsUpdate(current, latest string) bool {
	current = strings.TrimPrefix(current, "v")
	latest = strings.TrimPrefix(latest, "v")
	if current == "dev" || current == "unknown" || current == "" {
		return true
	}
	return current != latest
}

// FindAsset selects the correct asset for this OS/architecture.
func FindAsset(assets []Asset) (*Asset, error) {
	return findAssetForOS(assets, runtime.GOOS, runtime.GOARCH)
}

func findAssetForOS(assets []Asset, goos, goarch string) (*Asset, error) {
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	suffix := fmt.Sprintf("_%s_%s%s", goos, goarch, ext)
	for i := range assets {
		if strings.HasSuffix(assets[i].Name, suffix) {
			return &assets[i], nil
		}
	}
	return nil, fmt.Errorf("no asset matching %s/%s", goos, goarch)
}

// binaryName returns the expected binary filename in the archive.
func binaryName() string {
	if runtime.GOOS == "windows" {
		return "ccm.exe"
	}
	return "ccm"
}

// DownloadAndReplace downloads a release asset and atomically replaces the
// running binary. The temp file is created in the same directory as the
// binary to ensure same-filesystem rename.
func DownloadAndReplace(assetURL string) error {
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locating current binary: %w", err)
	}
	execPath, err = filepath.EvalSymlinks(execPath)
	if err != nil {
		return fmt.Errorf("resolving binary path: %w", err)
	}

	resp, err := http.Get(assetURL)
	if err != nil {
		return fmt.Errorf("downloading release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}

	var binaryData []byte
	if runtime.GOOS == "windows" {
		// Windows releases are .zip — must read fully into memory
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("reading archive: %w", err)
		}
		binaryData, err = extractBinaryFromZip(body)
		if err != nil {
			return err
		}
	} else {
		binaryData, err = extractBinaryFromTarGz(resp.Body)
		if err != nil {
			return err
		}
	}

	// Write to temp file in same directory (same filesystem = atomic rename)
	dir := filepath.Dir(execPath)
	tmp, err := os.CreateTemp(dir, ".ccm-update-*")
	if err != nil {
		return fmt.Errorf("creating temp file: %w (try: sudo ccm update)", err)
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(binaryData); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(0755); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}

	if runtime.GOOS == "windows" {
		// Windows cannot replace a running executable directly.
		// Rename the current binary out of the way first.
		oldPath := execPath + ".old"
		os.Remove(oldPath) // clean up from a previous update
		if err := os.Rename(execPath, oldPath); err != nil {
			os.Remove(tmpName)
			return fmt.Errorf("replacing binary: %w", err)
		}
		if err := os.Rename(tmpName, execPath); err != nil {
			// Rollback: restore the old binary
			os.Rename(oldPath, execPath)
			os.Remove(tmpName)
			return fmt.Errorf("replacing binary: %w", err)
		}
		os.Remove(oldPath) // best-effort cleanup
	} else {
		if err := os.Rename(tmpName, execPath); err != nil {
			os.Remove(tmpName)
			return fmt.Errorf("replacing binary: %w (try: sudo ccm update)", err)
		}
	}
	return nil
}

// extractBinaryFromTarGz reads a tar.gz stream and returns the ccm binary contents.
func extractBinaryFromTarGz(r io.Reader) ([]byte, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("decompressing archive: %w", err)
	}
	defer gz.Close()

	name := binaryName()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading archive: %w", err)
		}
		if filepath.Base(hdr.Name) == name && !hdr.FileInfo().IsDir() {
			data, err := io.ReadAll(tr)
			if err != nil {
				return nil, fmt.Errorf("reading binary from archive: %w", err)
			}
			return data, nil
		}
	}
	return nil, fmt.Errorf("%s binary not found in archive", name)
}

// extractBinaryFromZip reads a zip archive from memory and returns the ccm binary contents.
func extractBinaryFromZip(data []byte) ([]byte, error) {
	name := binaryName()
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("reading zip archive: %w", err)
	}
	for _, f := range r.File {
		if filepath.Base(f.Name) == name && !f.FileInfo().IsDir() {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("opening %s in archive: %w", name, err)
			}
			defer rc.Close()
			binary, err := io.ReadAll(rc)
			if err != nil {
				return nil, fmt.Errorf("reading %s from archive: %w", name, err)
			}
			return binary, nil
		}
	}
	return nil, fmt.Errorf("%s not found in zip archive", name)
}
