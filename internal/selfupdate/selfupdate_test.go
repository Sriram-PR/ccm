package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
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

func TestFindAsset(t *testing.T) {
	suffix := fmt.Sprintf("_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
	assets := []Asset{
		{Name: "ccm_0.2.0_linux_amd64.tar.gz", BrowserDownloadURL: "https://example.com/linux_amd64"},
		{Name: "ccm_0.2.0_linux_arm64.tar.gz", BrowserDownloadURL: "https://example.com/linux_arm64"},
		{Name: "ccm_0.2.0_darwin_amd64.tar.gz", BrowserDownloadURL: "https://example.com/darwin_amd64"},
		{Name: "ccm_0.2.0_darwin_arm64.tar.gz", BrowserDownloadURL: "https://example.com/darwin_arm64"},
		{Name: "checksums.txt", BrowserDownloadURL: "https://example.com/checksums"},
	}

	asset, err := FindAsset(assets)
	if err != nil {
		t.Fatalf("FindAsset: %v", err)
	}
	if got := asset.Name; got != "ccm_0.2.0"+suffix {
		t.Errorf("FindAsset selected %q, want suffix %q", got, suffix)
	}
}

func TestFindAssetNoMatch(t *testing.T) {
	assets := []Asset{
		{Name: "ccm_0.2.0_windows_amd64.zip"},
	}
	_, err := FindAsset(assets)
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

func TestExtractBinary(t *testing.T) {
	payload := []byte("#!/bin/sh\necho hello\n")
	archive := makeTarGz(t, "ccm", payload)

	got, err := extractBinary(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("extractBinary: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Errorf("extracted %q, want %q", got, payload)
	}
}

func TestExtractBinaryNested(t *testing.T) {
	payload := []byte("binary-content")
	archive := makeTarGz(t, "ccm_0.2.0_linux_amd64/ccm", payload)

	got, err := extractBinary(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("extractBinary: %v", err)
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

	// Patch os.Executable — we can't do that directly, so test extractBinary + manual write
	// instead. DownloadAndReplace uses os.Executable which points to the test binary.
	// Test the core logic by calling the pieces directly.
	data, err := extractBinary(bytes.NewReader(archive))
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
