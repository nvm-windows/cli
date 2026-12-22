package installer

import (
	"os"
	"path/filepath"
)

// RegisterInstalledVersions ensures all installed Node.js versions are
// represented in Windows Apps uninstall metadata.
func RegisterInstalledVersions() error {
	WriteSetupProgress("scan", "", "")
	versions := scanInstalledVersions()
	WriteSetupProgress("scan.done", "", "")
	for _, version := range versions {
		installDir := getRoot(version)
		nodeExe := filepath.Join(installDir, "node.exe")
		WriteSetupProgress("version.stat", version, nodeExe)
		if _, err := os.Stat(nodeExe); err != nil {
			continue
		}

		registerNodeVersion(version, installDir, "")
	}

	return nil
}
