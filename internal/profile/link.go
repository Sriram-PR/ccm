package profile

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/flock"
)

// SharedItems lists what gets symlinked from a profile to the shared directory.
// NOTE: projects/ is NOT symlinked — symlinks break claude -r session discovery
// (https://github.com/anthropics/claude-code/issues/24271). Instead, projects are
// synced via hard links at launch time by SyncProjects.
var SharedItems = []string{"plans", "plugins", "settings.json"}

// link symlinks shared items from a profile into the shared directory.
// If the profile has existing data for an item, it is merged into shared first.
// Use LinkAll for the lock-protected public API.
func link(p Profile) error {
	sharedDir := config.SharedDir()

	for _, item := range SharedItems {
		profileItem := filepath.Join(p.Dir, item)
		sharedItem := filepath.Join(sharedDir, item)

		// Already a symlink pointing to shared — skip
		if target, err := os.Readlink(profileItem); err == nil {
			abs, _ := filepath.Abs(target)
			sharedAbs, _ := filepath.Abs(sharedItem)
			if abs == sharedAbs {
				continue
			}
		}

		// Check if profile has real data for this item
		fi, err := os.Lstat(profileItem)
		if err == nil && fi.Mode()&os.ModeSymlink == 0 {
			// Real file/dir exists — merge into shared
			if fi.IsDir() {
				mr, err := mergeDir(profileItem, sharedItem)
				if err != nil {
					return fmt.Errorf("merging %s: %w", item, err)
				}
				if mr.Skipped > 0 {
					fmt.Fprintf(os.Stderr, "warn: %d file(s) in %s already existed in shared and were skipped\n", mr.Skipped, item)
					for _, f := range mr.NewerSkipped {
						fmt.Fprintf(os.Stderr, "  newer in profile, kept shared version: %s\n", f)
					}
				}
				// Create temp symlink before removing dir, so a crash always
				// leaves either the original dir or the temp symlink in place.
				tmpLink := profileItem + ".link-tmp"
				os.Remove(tmpLink) // clean up any stale temp
				if err := os.Symlink(sharedItem, tmpLink); err != nil {
					return fmt.Errorf("creating temp symlink for %s: %w", item, err)
				}
				// Re-check that profileItem is still a real directory (not swapped to a symlink)
				if fi2, err := os.Lstat(profileItem); err != nil || fi2.Mode()&os.ModeSymlink != 0 {
					os.Remove(tmpLink)
					return fmt.Errorf("aborting: %s changed unexpectedly during link", profileItem)
				}
				if err := os.RemoveAll(profileItem); err != nil {
					os.Remove(tmpLink)
					return fmt.Errorf("removing %s after merge: %w", profileItem, err)
				}
				if err := os.Rename(tmpLink, profileItem); err != nil {
					return fmt.Errorf("moving symlink into place for %s: %w", item, err)
				}
			} else {
				// Regular file (e.g. settings.json) — atomic swap via temp symlink
				if _, err := os.Stat(sharedItem); os.IsNotExist(err) {
					if err := os.MkdirAll(filepath.Dir(sharedItem), 0700); err != nil {
						return err
					}
					if err := copyFile(profileItem, sharedItem); err != nil {
						return fmt.Errorf("copying %s to shared: %w", item, err)
					}
				}
				tmpLink := profileItem + ".link-tmp"
				os.Remove(tmpLink)
				if err := os.Symlink(sharedItem, tmpLink); err != nil {
					return fmt.Errorf("creating temp symlink for %s: %w", item, err)
				}
				// Atomic: rename replaces the regular file with the symlink
				if err := os.Rename(tmpLink, profileItem); err != nil {
					os.Remove(tmpLink)
					return fmt.Errorf("swapping %s with symlink: %w", item, err)
				}
			}
		} else if os.IsNotExist(err) {
			// Nothing exists in profile — ensure shared item exists
			if isDir := isDirItem(item); isDir {
				if err := os.MkdirAll(sharedItem, 0700); err != nil {
					return err
				}
			}
		}

		// Remove stale symlink if present (points to wrong target)
		if fi, err := os.Lstat(profileItem); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(profileItem); err != nil {
				return fmt.Errorf("removing stale symlink %s: %w", profileItem, err)
			}
		}

		// Create symlink if not yet in place (nothing existed, or stale symlink was removed)
		if _, err := os.Lstat(profileItem); os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(profileItem), 0700); err != nil {
				return err
			}
			if err := os.Symlink(sharedItem, profileItem); err != nil {
				return fmt.Errorf("symlinking %s: %w", item, err)
			}
		}
	}

	// Sync projects via hard links (not symlinks — see SharedItems comment)
	if err := SyncProjects(p); err != nil {
		return fmt.Errorf("syncing projects: %w", err)
	}

	return nil
}

// unlink removes symlinks and copies shared data back into the profile.
// Copies data to a temp location first, then removes symlink, then renames
// into place — so a crash never leaves the profile without data.
// Use UnlinkAll for the lock-protected public API.
func unlink(p Profile) error {
	sharedDir := config.SharedDir()

	for _, item := range SharedItems {
		profileItem := filepath.Join(p.Dir, item)
		sharedItem := filepath.Join(sharedDir, item)

		fi, err := os.Lstat(profileItem)
		if err != nil {
			continue // item doesn't exist, nothing to unlink
		}
		if fi.Mode()&os.ModeSymlink == 0 {
			continue // not a symlink, skip
		}

		// Copy shared data to a temp location first
		sharedFi, err := os.Stat(sharedItem)
		if err != nil {
			// shared item doesn't exist; just remove the dangling symlink
			if err := os.Remove(profileItem); err != nil {
				return fmt.Errorf("removing symlink %s: %w", profileItem, err)
			}
			continue
		}

		tmpItem := profileItem + ".unlink-tmp"
		os.RemoveAll(tmpItem) // clean up any stale temp from a previous crash
		if sharedFi.IsDir() {
			if err := copyDir(sharedItem, tmpItem); err != nil {
				os.RemoveAll(tmpItem)
				return fmt.Errorf("copying %s back: %w", item, err)
			}
		} else {
			if err := copyFile(sharedItem, tmpItem); err != nil {
				os.Remove(tmpItem)
				return fmt.Errorf("copying %s back: %w", item, err)
			}
		}

		// Now safe to remove the symlink
		if err := os.Remove(profileItem); err != nil {
			os.RemoveAll(tmpItem)
			return fmt.Errorf("removing symlink %s: %w", profileItem, err)
		}

		// Rename temp copy into place
		if err := os.Rename(tmpItem, profileItem); err != nil {
			return fmt.Errorf("moving %s into place: %w", item, err)
		}
	}

	return nil
}

// withLinkLock acquires an advisory file lock to prevent concurrent link/unlink.
func withLinkLock(fn func() error) error {
	lockPath := filepath.Join(config.CCMHome(), "link.lock")
	lf, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("opening link lock: %w", err)
	}
	defer lf.Close()

	if err := flock.Exclusive(lf.Fd()); err != nil {
		return fmt.Errorf("acquiring link lock: %w", err)
	}
	defer flock.Unlock(lf.Fd())

	return fn()
}

// LinkOne links a single profile to the shared directory.
func LinkOne(name string) error {
	return withLinkLock(func() error {
		p, err := Get(name)
		if err != nil {
			return err
		}
		return link(p)
	})
}

// UnlinkOne unlinks a single profile from the shared directory.
func UnlinkOne(name string) error {
	return withLinkLock(func() error {
		p, err := Get(name)
		if err != nil {
			return err
		}
		if !p.IsLinked() {
			return fmt.Errorf("profile '%s' is not linked", name)
		}
		return unlink(p)
	})
}

// LinkAll links all existing profiles to the shared directory.
func LinkAll() ([]string, error) {
	var linked []string
	err := withLinkLock(func() error {
		profiles, err := List()
		if err != nil {
			return err
		}
		for _, p := range profiles {
			if err := link(p); err != nil {
				return fmt.Errorf("linking '%s': %w", p.Name, err)
			}
			linked = append(linked, p.Name)
		}
		return nil
	})
	return linked, err
}

// UnlinkAll unlinks all profiles from the shared directory.
func UnlinkAll() ([]string, error) {
	var unlinked []string
	err := withLinkLock(func() error {
		profiles, err := List()
		if err != nil {
			return err
		}
		for _, p := range profiles {
			if !p.IsLinked() {
				continue
			}
			if err := unlink(p); err != nil {
				return fmt.Errorf("unlinking '%s': %w", p.Name, err)
			}
			unlinked = append(unlinked, p.Name)
		}
		return nil
	})
	return unlinked, err
}

// mergeResult holds details about a merge operation.
type mergeResult struct {
	Skipped      int
	NewerSkipped []string // relative paths where profile version was newer than shared
}

// mergeDir copies files from src into dst without overwriting existing files.
// Returns details about the merge including which files were skipped.
func mergeDir(src, dst string) (mergeResult, error) {
	var result mergeResult
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)

		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}

		// Don't overwrite existing files in shared
		targetInfo, statErr := os.Stat(target)
		if statErr == nil {
			result.Skipped++
			// Check if the profile version is newer
			srcInfo, err := d.Info()
			if err == nil && srcInfo.ModTime().After(targetInfo.ModTime()) {
				result.NewerSkipped = append(result.NewerSkipped, rel)
			}
			return nil
		}

		return copyFile(path, target)
	})
	return result, err
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".copy-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	// Strip group/other bits to enforce profile directory privacy (0700)
	if err := tmp.Chmod(info.Mode().Perm() & 0700); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if _, err := tmp.Write(data); err != nil {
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
	return os.Rename(tmpName, dst)
}

func isDirItem(item string) bool {
	return item == "plans" || item == "plugins"
}

// CountSharedProjects returns the number of project directories in the shared store.
func CountSharedProjects(sharedDir string) (int, error) {
	entries, err := os.ReadDir(filepath.Join(sharedDir, "projects"))
	if err != nil {
		return 0, err
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() {
			count++
		}
	}
	return count, nil
}

// SyncProjects synchronises the profile's projects/ directory with the shared
// store using hard links. Hard links avoid the symlink path-resolution bug in
// Claude Code while still letting every profile see the same session files.
// New or updated files in either direction are hard-linked (or copied if hard
// linking fails). Called before launching Claude so the profile is up-to-date.
func SyncProjects(p Profile) error {
	sharedProjects := filepath.Join(config.SharedDir(), "projects")
	profileProjects := filepath.Join(p.Dir, "projects")

	if err := os.MkdirAll(sharedProjects, 0700); err != nil {
		return err
	}
	if err := os.MkdirAll(profileProjects, 0700); err != nil {
		return err
	}

	// If projects/ is a legacy symlink, replace it with a real directory first.
	if fi, err := os.Lstat(profileProjects); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(profileProjects); err != nil {
			return fmt.Errorf("removing legacy projects symlink: %w", err)
		}
		if err := os.MkdirAll(profileProjects, 0700); err != nil {
			return err
		}
	}

	// Sync shared → profile (hard-link new files into profile)
	if err := hardLinkSync(sharedProjects, profileProjects); err != nil {
		return fmt.Errorf("syncing shared→profile: %w", err)
	}

	// Sync profile → shared (hard-link new files into shared)
	if err := hardLinkSync(profileProjects, sharedProjects); err != nil {
		return fmt.Errorf("syncing profile→shared: %w", err)
	}

	return nil
}

// RefreshFromDefault syncs session files from the default Claude config's
// projects directory into the shared store and then into all linked profiles.
// Returns the number of project directories synced.
func RefreshFromDefault(defaultProjects string) (int, error) {
	sharedProjects := filepath.Join(config.SharedDir(), "projects")
	if err := os.MkdirAll(sharedProjects, 0700); err != nil {
		return 0, err
	}

	// Count projects
	entries, err := os.ReadDir(defaultProjects)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() {
			count++
		}
	}

	// Sync default ↔ shared (bidirectional)
	if err := hardLinkSync(defaultProjects, sharedProjects); err != nil {
		return 0, fmt.Errorf("syncing default→shared: %w", err)
	}
	if err := hardLinkSync(sharedProjects, defaultProjects); err != nil {
		return 0, fmt.Errorf("syncing shared→default: %w", err)
	}

	// Sync shared → all linked profiles
	profiles, err := List()
	if err != nil {
		return count, err
	}
	for _, p := range profiles {
		if !p.IsLinked() {
			continue
		}
		if err := SyncProjects(p); err != nil {
			return count, fmt.Errorf("syncing to '%s': %w", p.Name, err)
		}
	}

	return count, nil
}

// hardLinkSync ensures every file in src also exists in dst and is up-to-date.
// New files are hard-linked (or copied if cross-device). Existing files are
// replaced if the src version has a newer modification time.
func hardLinkSync(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)

		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}

		// Skip symlinks — only sync real files
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}

		srcInfo, err := d.Info()
		if err != nil {
			return err
		}

		// If target exists, only replace if src is newer
		if dstInfo, err := os.Lstat(target); err == nil {
			if !srcInfo.ModTime().After(dstInfo.ModTime()) {
				return nil // dst is same age or newer, skip
			}
			if err := os.Remove(target); err != nil {
				return fmt.Errorf("removing stale %s: %w", rel, err)
			}
		}

		// Try hard link first; fall back to copy if cross-device
		if err := os.Link(path, target); err != nil {
			return copyFile(path, target)
		}
		return nil
	})
}
