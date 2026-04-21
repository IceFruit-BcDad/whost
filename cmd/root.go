package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"whost/internal/backup"
	"whost/internal/elevate"
	"whost/internal/hosts"
)

var (
	flagHostsPath   string
	flagNoBackup    bool
	flagYes         bool
	flagQuiet       bool
	flagJSON        bool
	flagElevatedRes string

	// Filled via -ldflags at build time.
	version = "dev"
	commit  = "none"
	date    = "unknown"

	outBuf bytes.Buffer
	errBuf bytes.Buffer
)

// Stdout returns the writer for command output. Commands must use this
// instead of os.Stdout so elevated-child output can be captured and forwarded.
func Stdout() io.Writer { return &outBuf }

// Stderr returns the writer for command diagnostics.
func Stderr() io.Writer { return &errBuf }

// Printf writes to the buffered stdout.
func Printf(format string, a ...any) { fmt.Fprintf(&outBuf, format, a...) }

// Errf writes to the buffered stderr.
func Errf(format string, a ...any) { fmt.Fprintf(&errBuf, format, a...) }

var rootCmd = &cobra.Command{
	Use:   "whost",
	Short: "Manage the Windows hosts file (list/add/rm/edit/search/enable/disable)",
	Long: `whost is a CLI for managing the Windows hosts file.
Read-only commands run without elevation. Write commands auto-trigger UAC.
Every write creates a timestamped backup in %ProgramData%\whost\backups.`,
	SilenceErrors: true,
	SilenceUsage:  true,
}

// Execute runs the root command and handles output flushing / elevated-child handoff.
func Execute() {
	filterElevatedFlag()

	err := rootCmd.Execute()
	exitCode := 0
	if err != nil {
		Errf("error: %v\n", err)
		exitCode = 1
	}

	if flagElevatedRes != "" {
		// Elevated child: hand results to the parent via the result file and exit.
		_ = elevate.WriteChildResult(flagElevatedRes, elevate.Result{
			Stdout:   outBuf.String(),
			Stderr:   errBuf.String(),
			ExitCode: exitCode,
		})
	} else {
		// Normal path: flush to the real console.
		if outBuf.Len() > 0 {
			_, _ = os.Stdout.Write(outBuf.Bytes())
		}
		if errBuf.Len() > 0 {
			_, _ = os.Stderr.Write(errBuf.Bytes())
		}
	}
	os.Exit(exitCode)
}

// filterElevatedFlag extracts --elevated-result <path> from os.Args before cobra parses.
func filterElevatedFlag() {
	args := os.Args
	out := make([]string, 0, len(args))
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--elevated-result" && i+1 < len(args) {
			flagElevatedRes = args[i+1]
			i += 2
			continue
		}
		if strings.HasPrefix(a, "--elevated-result=") {
			flagElevatedRes = strings.TrimPrefix(a, "--elevated-result=")
			i++
			continue
		}
		out = append(out, a)
		i++
	}
	os.Args = out
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagHostsPath, "hosts", "", "hosts file path (overrides WHOST_HOSTS_PATH and system default)")
	rootCmd.PersistentFlags().BoolVar(&flagNoBackup, "no-backup", false, "skip automatic backup before writes")
	rootCmd.PersistentFlags().BoolVarP(&flagYes, "yes", "y", false, "assume yes for confirmation prompts")
	rootCmd.PersistentFlags().BoolVarP(&flagQuiet, "quiet", "q", false, "suppress non-error output")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "output JSON (where supported)")

	rootCmd.AddCommand(versionCmd)
}

// hostsPath resolves the current hosts path per root flags and env.
func hostsPath() string { return hosts.ResolvePath(flagHostsPath) }

// loadFile reads and parses the current hosts file.
func loadFile() (*hosts.File, error) {
	p := hostsPath()
	f, err := hosts.ParseFile(p)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", p, err)
	}
	return f, nil
}

// saveFile snapshots (unless --no-backup) then atomically writes the file.
func saveFile(f *hosts.File) (string, error) {
	p := hostsPath()
	var bakPath string
	if !flagNoBackup {
		bp, err := backup.Snapshot(p)
		if err != nil {
			return "", fmt.Errorf("backup: %w", err)
		}
		bakPath = bp
		_ = backup.Rotate(backup.DefaultKeep)
	}
	if err := f.WriteFile(p); err != nil {
		return bakPath, fmt.Errorf("write %s: %w", p, err)
	}
	return bakPath, nil
}

// ensureElevated re-launches under UAC if the hosts path needs it.
// Skips elevation when user points at a non-system file (--hosts or WHOST_HOSTS_PATH),
// which makes tests and dry-runs friction-free.
func ensureElevated() error {
	if flagHostsPath != "" || os.Getenv("WHOST_HOSTS_PATH") != "" {
		return nil
	}
	if !elevate.Supported() {
		return nil
	}
	if elevate.IsElevated() {
		return nil
	}
	relaunched, err := elevate.Relaunch()
	if relaunched && err != nil {
		return err
	}
	if relaunched {
		os.Exit(0) // unreachable: Relaunch calls os.Exit on success.
	}
	return nil
}

// confirm asks y/N unless --yes is set. Uses real stderr/stdin; prompts bypass the output buffer
// because they need to be visible immediately.
func confirm(prompt string) bool {
	if flagYes {
		return true
	}
	fmt.Fprintf(os.Stderr, "%s [y/N] ", prompt)
	var resp string
	_, _ = fmt.Fscanln(os.Stdin, &resp)
	resp = strings.TrimSpace(strings.ToLower(resp))
	return resp == "y" || resp == "yes"
}

// ErrCanceled is returned when the user declines a confirmation.
var ErrCanceled = errors.New("canceled")

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		Printf("whost %s (%s, built %s)\n", version, commit, date)
	},
}
