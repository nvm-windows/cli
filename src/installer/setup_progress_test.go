package installer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteSetupProgressNoopWhenUnset(t *testing.T) {
	resetSetupProgressForTest()
	t.Setenv("NVM_SETUP_PROGRESS", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "progress.txt")
	WriteSetupProgress("start", "", "")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("unset NVM_SETUP_PROGRESS wrote a progress file")
	}
}

func TestWriteSetupProgressAdvances(t *testing.T) {
	resetSetupProgressForTest()
	path := filepath.Join(t.TempDir(), "progress.txt")
	t.Setenv("NVM_SETUP_PROGRESS", path)

	WriteSetupProgress("start", "", "")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile start: %v", err)
	}
	if string(got) != "step=start\n" {
		t.Fatalf("start progress = %q", got)
	}

	WriteSetupProgress("version.stat", "22.15.0", `C:\nvm\v22.15.0\node.exe`)
	got, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile version.stat: %v", err)
	}
	want := "step=version.stat\nversion=22.15.0\nnode=C:\\nvm\\v22.15.0\\node.exe\n"
	if string(got) != want {
		t.Fatalf("version progress = %q, want %q", got, want)
	}
}

func TestWriteSetupProgressTimeoutSkipsLaterWrites(t *testing.T) {
	resetSetupProgressForTest()
	path := filepath.Join(t.TempDir(), "progress.txt")
	t.Setenv("NVM_SETUP_PROGRESS", path)

	setupProgressWrite = func(path, body string) error {
		time.Sleep(2 * time.Second)
		return writeSetupProgressFile(path, body)
	}

	started := time.Now()
	WriteSetupProgress("scan", "", "")
	if time.Since(started) > time.Second {
		t.Fatalf("blocked progress write waited too long: %s", time.Since(started))
	}
	if !setupProgressDisabled.Load() {
		t.Fatal("progress writes were not disabled after the first timeout")
	}

	setupProgressWrite = writeSetupProgressFile
	WriteSetupProgress("scan.done", "", "")
	if _, err := os.Stat(path); err == nil {
		t.Fatal("later progress write ran after the timeout")
	}
}

func TestRegisterInstalledVersionsSucceedsWhenProgressWriteBlocks(t *testing.T) {
	resetSetupProgressForTest()
	root := t.TempDir()
	setTestSetting(t, "root", root)
	createInstalledVersion(t, root, "22.15.0")
	path := filepath.Join(t.TempDir(), "progress.txt")
	t.Setenv("NVM_SETUP_PROGRESS", path)
	setupProgressWrite = func(path, body string) error {
		time.Sleep(2 * time.Second)
		return writeSetupProgressFile(path, body)
	}

	if err := RegisterInstalledVersions(); err != nil {
		t.Fatalf("RegisterInstalledVersions: %v", err)
	}
}
