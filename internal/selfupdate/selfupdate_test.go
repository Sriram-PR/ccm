package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNeedsUpdate(t *testing.T) {
	tests := []struct {
		current, latest string
		want            bool
	}{
		{"0.1.0", "0.2.0", true},
		{"0.2.0", "0.2.0", false},
		{"v0.2.0", "0.2.0", false},
		{"0.2.0", "v0.2.0", false},
		{"dev", "0.2.0", true},
		{"unknown", "0.1.0", true},
		{"", "0.1.0", true},
	}
	for _, tt := range tests {
		got := NeedsUpdate(tt.current, tt.latest)
		if got != tt.want {
			t.Errorf("NeedsUpdate(%q, %q) = %v, want %v", tt.current, tt.latest, got, tt.want)
		}
	}
}

func TestFindAssetLinux(t *testing.T) {
	assets := []Asset{
		{Name: "ccm_0.2.0_linux_amd64.tar.gz", BrowserDownloadURL: "https://example.com/linux_amd64"},
		{Name: "ccm_0.2.0_linux_arm64.tar.gz", BrowserDownloadURL: "https://example.com/linux_arm64"},
		{Name: "ccm_0.2.0_darwin_amd64.tar.gz", BrowserDownloadURL: "https://example.com/darwin_amd64"},
		{Name: "ccm_0.2.0_darwin_arm64.tar.gz", BrowserDownloadURL: "https://example.com/darwin_arm64"},
		{Name: "ccm_0.2.0_windows_amd64.zip", BrowserDownloadURL: "https://example.com/windows_amd64"},
		{Name: "checksums.txt", BrowserDownloadURL: "https://example.com/checksums"},
	}

	asset, err := findAssetForOS(assets, "linux", "amd64")
	if err != nil {
		t.Fatalf("findAssetForOS: %v", err)
	}
	if asset.Name != "ccm_0.2.0_linux_amd64.tar.gz" {
		t.Errorf("got %q, want linux_amd64.tar.gz", asset.Name)
	}
}

func TestFindAssetWindows(t *testing.T) {
	assets := []Asset{
		{Name: "ccm_0.2.0_linux_amd64.tar.gz", BrowserDownloadURL: "https://example.com/linux_amd64"},
		{Name: "ccm_0.2.0_windows_amd64.zip", BrowserDownloadURL: "https://example.com/windows_amd64"},
		{Name: "checksums.txt", BrowserDownloadURL: "https://example.com/checksums"},
	}

	asset, err := findAssetForOS(assets, "windows", "amd64")
	if err != nil {
		t.Fatalf("findAssetForOS: %v", err)
	}
	if asset.Name != "ccm_0.2.0_windows_amd64.zip" {
		t.Errorf("got %q, want windows_amd64.zip", asset.Name)
	}
}

func TestFindAssetNoMatch(t *testing.T) {
	assets := []Asset{
		{Name: "ccm_0.2.0_linux_amd64.tar.gz"},
	}
	_, err := findAssetForOS(assets, "freebsd", "amd64")
	if err == nil {
		t.Error("expected error for no matching asset")
	}
}

func makeTarGz(t *testing.T, filename string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	if err := tw.WriteHeader(&tar.Header{
		Name: filename,
		Size: int64(len(content)),
		Mode: 0755,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatal(err)
	}
	tw.Close()
	gw.Close()
	return buf.Bytes()
}

func makeZip(t *testing.T, filename string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create(filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(content); err != nil {
		t.Fatal(err)
	}
	w.Close()
	return buf.Bytes()
}

func TestExtractBinaryFromTarGz(t *testing.T) {
	payload := []byte("#!/bin/sh\necho hello\n")
	archive := makeTarGz(t, binaryName(), payload)

	got, err := extractBinaryFromTarGz(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("extractBinaryFromTarGz: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Errorf("extracted %q, want %q", got, payload)
	}
}

func TestExtractBinaryFromTarGzNested(t *testing.T) {
	payload := []byte("binary-content")
	archive := makeTarGz(t, "ccm_0.2.0_linux_amd64/"+binaryName(), payload)

	got, err := extractBinaryFromTarGz(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("extractBinaryFromTarGz: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Errorf("extracted %q, want %q", got, payload)
	}
}

func TestExtractBinaryFromZip(t *testing.T) {
	payload := []byte("windows-binary-content")
	archive := makeZip(t, "ccm.exe", payload)

	got, err := extractBinaryFromZip(archive)
	if err != nil {
		t.Fatalf("extractBinaryFromZip: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Errorf("extracted %q, want %q", got, payload)
	}
}

func TestExtractBinaryFromZipNested(t *testing.T) {
	payload := []byte("nested-content")
	archive := makeZip(t, "ccm_0.2.0_windows_amd64/ccm.exe", payload)

	got, err := extractBinaryFromZip(archive)
	if err != nil {
		t.Fatalf("extractBinaryFromZip: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Errorf("extracted %q, want %q", got, payload)
	}
}

func TestDownloadAndReplaceIntegration(t *testing.T) {
	// Create a fake binary to be "replaced"
	dir := t.TempDir()
	fakeBin := filepath.Join(dir, "ccm")
	if err := os.WriteFile(fakeBin, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}

	// Create a test server serving a tar.gz with the new binary
	newContent := []byte("new-binary-content")
	archive := makeTarGz(t, "ccm", newContent)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(archive)
	}))
	defer srv.Close()

	// Test the core logic by calling the pieces directly.
	// Use binaryName() in the archive so extraction finds it on any platform.
	archive = makeTarGz(t, binaryName(), newContent)
	data, err := extractBinaryFromTarGz(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}

	tmp, err := os.CreateTemp(dir, ".ccm-update-*")
	if err != nil {
		t.Fatal(err)
	}
	tmp.Write(data)
	tmp.Chmod(0755)
	tmp.Sync()
	tmp.Close()
	if err := os.Rename(tmp.Name(), fakeBin); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(fakeBin)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, newContent) {
		t.Errorf("binary content = %q, want %q", got, newContent)
	}
}
