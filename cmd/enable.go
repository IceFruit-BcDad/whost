package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var enableCmd = &cobra.Command{
	Use:   "enable <HOST> [HOST...]",
	Short: "Enable (uncomment) matching hosts entries",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setEnabled(args, true)
	},
}

var disableCmd = &cobra.Command{
	Use:   "disable <HOST> [HOST...]",
	Short: "Disable (comment out) matching hosts entries",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setEnabled(args, false)
	},
}

func setEnabled(hostnames []string, enabled bool) error {
	if err := ensureElevated(); err != nil {
		return err
	}
	f, err := loadFile()
	if err != nil {
		return err
	}
	n := f.SetEnabled(hostnames, enabled)
	if n == 0 {
		verb := "enable"
		if !enabled {
			verb = "disable"
		}
		return fmt.Errorf("no matching entries to %s: %v", verb, hostnames)
	}
	bak, err := saveFile(f)
	if err != nil {
		return err
	}
	state := "enabled"
	if !enabled {
		state = "disabled"
	}
	Printf("%s: %d entr%s\n", state, n, plural(n, "y", "ies"))
	if bak != "" {
		Printf("backup: %s\n", bak)
	}
	return nil
}

func init() {
	rootCmd.AddCommand(enableCmd)
	rootCmd.AddCommand(disableCmd)
}
