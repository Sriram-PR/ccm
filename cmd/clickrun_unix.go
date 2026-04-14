//go:build !windows

package cmd

func isDoubleClicked() bool {
	return false
}
