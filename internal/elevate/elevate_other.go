//go:build !windows

package elevate

// Result is kept identical across platforms so callers can compile cross-platform.
type Result struct {
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	ExitCode int    `json:"exit_code"`
}

// Supported reports whether elevation is possible on this OS.
func Supported() bool { return false }

// IsElevated on non-Windows assumes euid 0 is privileged enough;
// but hosts editing on non-Windows typically only needs sudo, so we just return true
// and let file permissions reject the write if the user isn't root.
// This keeps cross-platform tests simple.
func IsElevated() bool { return true }

// Options mirrors the Windows-only type so cross-platform callers compile.
type Options struct{ Interactive bool }

// Relaunch is a no-op on non-Windows.
func Relaunch() (bool, error) { return false, nil }

// RelaunchWith is a no-op on non-Windows.
func RelaunchWith(_ Options) (bool, error) { return false, nil }

// WriteChildResult is a no-op on non-Windows since elevation is not used.
func WriteChildResult(_ string, _ Result) error { return nil }
