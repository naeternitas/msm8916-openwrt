package main

// VoLTE registration for the display: imsd (the AP-side IMS stack) rewrites a small JSON file on every change of its
// registration. The file alone can be stale (imsd killed, router crash), so it only counts while the process exists.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

var imsStatusFile = "/var/run/imsd/status.json"

type imsStatus struct {
	Registered bool  `json:"registered"`
	Since      int64 `json:"since"`
	Updated    int64 `json:"updated"`
}

func imsdRunning() bool {
	comms, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, p := range comms {
		if strings.TrimSpace(readTrim(p)) == "imsd" {
			return true
		}
	}
	return false
}

// readVoLTE reports whether the line is registered on IMS right now.
func readVoLTE() bool {
	b, err := os.ReadFile(imsStatusFile)
	if err != nil {
		return false
	}
	var s imsStatus
	if json.Unmarshal(b, &s) != nil || !s.Registered {
		return false
	}
	return imsdRunning()
}
