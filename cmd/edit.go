package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"whost/internal/backup"
	"whost/internal/elevate"
	"whost/internal/tui"
)

var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Open a nano-style editor on the hosts file",
	RunE: func(cmd *cobra.Command, args []string) error {
		// TUI needs a real terminal. Use interactive elevation so the new
		// elevated process gets its own VISIBLE console — the default elevation
		// path hides the window and captures output via a result file, which
		// makes bubbletea render into a hidden console that the user can't use.
		if flagHostsPath == "" && os.Getenv("WHOST_HOSTS_PATH") == "" &&
			elevate.Supported() && !elevate.IsElevated() {
			relaunched, err := elevate.RelaunchWith(elevate.Options{Interactive: true})
			if relaunched && err != nil {
				return err
			}
			if relaunched {
				os.Exit(0)
			}
		}

		path := hostsPath()
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		edited, saved, err := tui.Run(path, string(data))
		if err != nil {
			return err
		}
		if !saved {
			Printf("no changes written\n")
			return nil
		}

		var bakPath string
		if !flagNoBackup {
			bp, err := backup.Snapshot(path)
			if err != nil {
				return fmt.Errorf("backup: %w", err)
			}
			bakPath = bp
			_ = backup.Rotate(backup.DefaultKeep)
		}
		if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
		Printf("saved: %s\n", path)
		if bakPath != "" {
			Printf("backup: %s\n", bakPath)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}
