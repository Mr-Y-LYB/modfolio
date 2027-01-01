package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOnboardingPersistence(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Modfolio")
	if tourSeen(dir) || tourSeen("") {
		t.Fatal("fresh tour")
	}
	if finishTour("") == nil {
		t.Fatal("missing config hidden")
	}
	if e := finishTour(dir); e != nil {
		t.Fatal(e)
	}
	if !tourSeen(dir) {
		t.Fatal("relaunch failed to restore marker")
	}
	b, e := os.ReadFile(filepath.Join(dir, tourMarker))
	if e != nil || string(b) != tourValue {
		t.Fatal("invalid persisted marker")
	}
	if e := finishTour(dir); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, tourMarker), []byte("broken"), 0600); e != nil {
		t.Fatal(e)
	}
	if tourSeen(dir) {
		t.Fatal("corrupt marker accepted")
	}
	if e := finishTour(dir); e != nil || !tourSeen(dir) {
		t.Fatal("could not recover marker")
	}
}
