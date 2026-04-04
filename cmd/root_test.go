package cmd

import "testing"

func TestIsKnownCommand(t *testing.T) {
	known := []string{
		"use", "profile", "p", "config", "status", "st", "s",
		"usage", "link", "unlink", "sync", "shell-init", "post-session",
		"which", "doctor", "help", "completion",
		"__complete", "__completeNoDesc", "__future_cobra_internal",
	}
	for _, name := range known {
		if !isKnownCommand(name) {
			t.Errorf("isKnownCommand(%q) = false, want true", name)
		}
	}

	unknown := []string{"work", "personal", "foo", "myprofile", ""}
	for _, name := range unknown {
		if isKnownCommand(name) {
			t.Errorf("isKnownCommand(%q) = true, want false", name)
		}
	}
}
