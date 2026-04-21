//go:build windows

package elevate

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Supported reports whether elevation is possible on this OS.
func Supported() bool { return true }

// IsElevated returns true if the current process token has admin privileges.
func IsElevated() bool {
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token); err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}

// Result is the JSON handoff written by an elevated child so the
// original (unelevated) parent can reproduce stdout/stderr and the exit code.
type Result struct {
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	ExitCode int    `json:"exit_code"`
}

// resultPath returns a per-invocation handoff path.
func resultPath(tag string) string {
	dir := filepath.Join(os.Getenv("ProgramData"), "whost")
	if dir == "whost" || os.Getenv("ProgramData") == "" {
		dir = filepath.Join(os.TempDir(), "whost")
	}
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, fmt.Sprintf("result-%d-%s.json", os.Getpid(), tag))
}

// Relaunch re-executes the current binary with UAC elevation (runas verb)
// and blocks until the child exits. Output and exit code are retrieved via
// a result-file handoff since elevated children cannot inherit stdio.
//
// If already elevated, returns (false, nil) so the caller can run inline.
// Options controls how the child process is launched after UAC.
type Options struct {
	// Interactive makes the new console window visible and skips the result-file
	// handoff. Use this for TUI commands (edit) that need a real terminal.
	// Non-interactive (default) hides the window and captures stdout/stderr/exitcode
	// via a JSON result file so the parent can replay them.
	Interactive bool
}

// Relaunch re-executes the current binary with UAC elevation (runas verb)
// in non-interactive mode. See RelaunchWith for interactive mode.
func Relaunch() (bool, error) { return RelaunchWith(Options{}) }

// RelaunchWith re-executes the current binary with UAC elevation.
//
// If already elevated, returns (false, nil) so the caller can run inline.
// If relaunched, blocks until the child exits and then calls os.Exit — callers
// treat a true return as "we will not come back".
func RelaunchWith(opts Options) (bool, error) {
	if IsElevated() {
		return false, nil
	}

	exe, err := os.Executable()
	if err != nil {
		return false, err
	}

	var childArgs []string
	var resPath string
	if opts.Interactive {
		childArgs = os.Args[1:]
		fmt.Fprintln(os.Stderr, "whost: opening editor in a new elevated window. Close it to return here.")
	} else {
		resPath = resultPath(fmt.Sprintf("%d", time.Now().UnixNano()))
		childArgs = append([]string{"--elevated-result", resPath}, os.Args[1:]...)
	}
	cwd, _ := os.Getwd()

	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	params, _ := syscall.UTF16PtrFromString(buildArgs(childArgs))
	dir, _ := syscall.UTF16PtrFromString(cwd)

	const SW_HIDE = 0
	const SW_SHOWNORMAL = 1
	const SEE_MASK_NOCLOSEPROCESS = 0x00000040
	const SEE_MASK_NOASYNC = 0x00000100

	nShow := int32(SW_HIDE)
	if opts.Interactive {
		nShow = SW_SHOWNORMAL
	}

	var info shellExecuteInfo
	info.cbSize = uint32(unsafe.Sizeof(info))
	info.fMask = SEE_MASK_NOCLOSEPROCESS | SEE_MASK_NOASYNC
	info.lpVerb = verb
	info.lpFile = file
	info.lpParameters = params
	info.lpDirectory = dir
	info.nShow = nShow

	if err := shellExecuteEx(&info); err != nil {
		if errors.Is(err, syscall.Errno(1223)) { // ERROR_CANCELLED
			return true, fmt.Errorf("administrator access denied")
		}
		return true, fmt.Errorf("ShellExecuteEx: %w", err)
	}
	if info.hProcess == 0 {
		return true, fmt.Errorf("ShellExecuteEx returned no process handle")
	}
	defer windows.CloseHandle(windows.Handle(info.hProcess))

	if _, err := windows.WaitForSingleObject(windows.Handle(info.hProcess), windows.INFINITE); err != nil {
		return true, err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(windows.Handle(info.hProcess), &code); err != nil {
		return true, err
	}

	// Replay the child's output only in non-interactive (captured) mode.
	if !opts.Interactive && resPath != "" {
		if data, err := os.ReadFile(resPath); err == nil {
			var res Result
			if json.Unmarshal(data, &res) == nil {
				if res.Stdout != "" {
					fmt.Fprint(os.Stdout, res.Stdout)
				}
				if res.Stderr != "" {
					fmt.Fprint(os.Stderr, res.Stderr)
				}
				if res.ExitCode != 0 {
					code = uint32(res.ExitCode)
				}
			}
		}
		_ = os.Remove(resPath) // defer can't fire past os.Exit below
	}
	os.Exit(int(code))
	return true, nil
}

// WriteChildResult writes a Result JSON to the path specified by --elevated-result.
// Child processes call this before exiting so the parent can reproduce output.
func WriteChildResult(path string, res Result) error {
	data, err := json.Marshal(res)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// buildArgs quotes each arg per Windows CommandLineToArgvW rules.
func buildArgs(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = quoteArg(a)
	}
	return strings.Join(out, " ")
}

func quoteArg(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\"") {
		return s
	}
	var sb strings.Builder
	sb.WriteByte('"')
	backslashes := 0
	for _, r := range s {
		switch r {
		case '\\':
			backslashes++
		case '"':
			for i := 0; i < backslashes*2+1; i++ {
				sb.WriteByte('\\')
			}
			backslashes = 0
			sb.WriteRune(r)
		default:
			for i := 0; i < backslashes; i++ {
				sb.WriteByte('\\')
			}
			backslashes = 0
			sb.WriteRune(r)
		}
	}
	for i := 0; i < backslashes*2; i++ {
		sb.WriteByte('\\')
	}
	sb.WriteByte('"')
	return sb.String()
}

// --- ShellExecuteEx binding ---

type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         windows.HWND
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     windows.Handle
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    windows.Handle
	dwHotKey     uint32
	hIconOrMon   windows.Handle
	hProcess     windows.Handle
}

var (
	modShell32        = windows.NewLazySystemDLL("shell32.dll")
	procShellExecuteW = modShell32.NewProc("ShellExecuteExW")
)

func shellExecuteEx(info *shellExecuteInfo) error {
	ret, _, err := procShellExecuteW.Call(uintptr(unsafe.Pointer(info)))
	if ret == 0 {
		return err
	}
	return nil
}
