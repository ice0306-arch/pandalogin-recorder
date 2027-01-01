package daemon

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/vodlabs-io/recorder/internal/vlconfig"
)

// Run before watchers/cloud start. The marker prevents a user-removed SOOP
// entry being silently imported again on the next launch. The original is read
// only, and ImportSOOPBackup makes a recovery copy before changing this profile.
func restoreOriginalSOOP(sf *vlconfig.StreamersFile, source, marker string) (vlconfig.StreamerImportResult, error) {
	if _, err := os.Stat(marker); err == nil {
		return vlconfig.StreamerImportResult{}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return vlconfig.StreamerImportResult{}, err
	}
	f, err := os.Open(source)
	if errors.Is(err, os.ErrNotExist) {
		return vlconfig.StreamerImportResult{}, nil
	}
	if err != nil {
		return vlconfig.StreamerImportResult{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, vlconfig.MaxStreamerBackupBytes+1))
	if err != nil {
		return vlconfig.StreamerImportResult{}, err
	}
	result, err := sf.ImportSOOPBackup(string(data))
	if err != nil {
		return result, err
	}
	err = os.WriteFile(marker, []byte("SOOP registrations restored by PandaLogin v6\n"), 0600)
	return result, err
}

func (a *App) restorePersonalSOOP() {
	if os.Getenv("VLREC_RESTORE_SOOP") != "1" {
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		a.log.Warn("Could not find original SOOP list", "error", err)
		return
	}
	result, err := restoreOriginalSOOP(a.strFile,
		filepath.Join(home, "Library", "Application Support", "vodlabs", "recorder", "streamers.toml"),
		filepath.Join(filepath.Dir(a.appCfg.Daemon.StreamersFilePath), "soop-migration-v6.done"))
	if err != nil {
		a.log.Warn("Could not restore original SOOP list; original remains unchanged", "error", err)
		return
	}
	if result.Added > 0 {
		a.log.Info("Restored original SOOP registrations", "added", result.Added, "backup", result.BackupPath)
	}
}
