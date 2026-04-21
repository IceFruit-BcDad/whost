package hosts

import (
	"os"
	"path/filepath"
)

// ResolvePath returns the hosts file path to operate on.
// Precedence: WHOST_HOSTS_PATH env > explicit override > system default.
func ResolvePath(override string) string {
	if override != "" {
		return override
	}
	if p := os.Getenv("WHOST_HOSTS_PATH"); p != "" {
		return p
	}
	return SystemDefault()
}

// SystemDefault is %SystemRoot%\System32\drivers\etc\hosts on Windows,
// /etc/hosts elsewhere (useful for cross-platform unit tests).
func SystemDefault() string {
	if root := os.Getenv("SystemRoot"); root != "" {
		return filepath.Join(root, "System32", "drivers", "etc", "hosts")
	}
	return "/etc/hosts"
}
