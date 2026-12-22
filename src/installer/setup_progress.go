package installer

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows"
)

const setupProgressTimeout = 250 * time.Millisecond

var (
	setupProgressDisabled atomic.Bool
	setupProgressInFlight atomic.Bool
	setupProgressWrite    = writeSetupProgressFile
)

func resetSetupProgressForTest() {
	setupProgressDisabled.Store(false)
	setupProgressInFlight.Store(false)
	setupProgressWrite = writeSetupProgressFile
}

// WriteSetupProgress records the current installer step when NVM_SETUP_PROGRESS is set.
// A blocked write is abandoned after 250 ms. Later writes are skipped.
func WriteSetupProgress(step, version, nodePath string) {
	path := strings.TrimSpace(os.Getenv("NVM_SETUP_PROGRESS"))
	if path == "" || setupProgressDisabled.Load() {
		return
	}
	if !setupProgressInFlight.CompareAndSwap(false, true) {
		return
	}

	body := "step=" + strings.TrimSpace(step) + "\n"
	if strings.TrimSpace(version) != "" {
		body += "version=" + strings.TrimSpace(version) + "\n"
	}
	if strings.TrimSpace(nodePath) != "" {
		body += "node=" + strings.TrimSpace(nodePath) + "\n"
	}

	done := make(chan struct{})
	go func() {
		defer setupProgressInFlight.Store(false)
		defer close(done)
		_ = setupProgressWrite(path, body)
	}()

	timer := time.NewTimer(setupProgressTimeout)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		setupProgressDisabled.Store(true)
	}
}

func writeSetupProgressFile(path, body string) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(body), 0o644); err != nil {
		return err
	}
	from, err := windows.UTF16PtrFromString(tmp)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING)
}

// SetupProgressHook adapts WriteSetupProgress for verifycache.
func SetupProgressHook(step, version, nodePath string) {
	WriteSetupProgress(step, version, nodePath)
}
