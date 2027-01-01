//go:build darwin

// The personal app always starts its bundled modified daemon. Keeping this in
// the app's executable avoids relying on a terminal or on the user's PATH.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		fail(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fail(err)
	}
	macOS := filepath.Dir(exe)
	env := map[string]string{
		"VLREC_LOG_MODE":         "file",
		"VLREC_CLOUD_LOG_MODE":   "file",
		"VLREC_DAEMON_LOG_MODE":  "file",
		"VLREC_SESSION_LOG_MODE": "file",
		"VLREC_SCRAPER_LOG_MODE": "file",
		"VLREC_RESTORE_SOOP":     "1",
		"VLREC_CONFIG_DIR":       filepath.Join(home, "Library", "Application Support", "PandaLogin Personal", "config"),
		"VLREC_CACHE_DIR":        filepath.Join(home, "Library", "Caches", "PandaLogin Personal"),
		"VLREC_DAEMON_PORT":      "14222",
		"VLREC_NATS_URL":         "nats://127.0.0.1:14222",
		"VLREC_APP_LOCK_PORT":    "47616",
		"VLREC_DAEMON_PATH":      filepath.Join(macOS, "vlrecd"),
		"VLREC_DEV_SPAWN_DAEMON": "1",
	}
	for key, value := range env {
		if err := os.Setenv(key, value); err != nil {
			fail(err)
		}
	}
	launcher := filepath.Join(macOS, "launcher")
	args := append([]string{launcher}, os.Args[1:]...)
	if err := syscall.Exec(launcher, args, os.Environ()); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "PandaLogin Recorder:", err)
	os.Exit(1)
}
