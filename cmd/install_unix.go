//go:build !windows

package cmd

func getWindowsUserPath() (string, error) {
	return "", nil // unused on Unix
}

func setWindowsUserPath(path string) error {
	return nil // unused on Unix
}
