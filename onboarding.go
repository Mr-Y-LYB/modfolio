package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// The only persisted onboarding value is a versioned, fixed non-secret marker.
// Storage is outside the random localhost origin so dismissal survives restart.
const tourMarker = "onboarding-v1.seen"
const tourValue = "seen\n"

func tourSeen(dir string) bool {
	if dir == "" {
		return false
	}
	f, e := os.Open(filepath.Join(dir, tourMarker))
	if e != nil {
		return false
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 16))
	return e == nil && string(b) == tourValue
}
func finishTour(dir string) error {
	if dir == "" {
		return errors.New("无法保存导览状态，下次可能再次显示")
	}
	if tourSeen(dir) {
		return nil
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return errors.New("无法保存导览状态，下次可能再次显示")
	}
	f, e := os.CreateTemp(dir, ".tour-")
	if e != nil {
		return errors.New("无法保存导览状态，下次可能再次显示")
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(tourValue)
	cl := f.Close()
	if e != nil || cl != nil {
		return errors.New("无法保存导览状态，下次可能再次显示")
	}
	if e = os.Rename(f.Name(), filepath.Join(dir, tourMarker)); e != nil && !tourSeen(dir) {
		return errors.New("无法保存导览状态，下次可能再次显示")
	}
	return nil
}
