package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:     "rm <HOST|IP> [HOST|IP...]",
	Aliases: []string{"del", "remove"},
	Short:   "Remove hosts entries matching the given hosts or IPs",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := ensureElevated(); err != nil {
			return err
		}
		f, err := loadFile()
		if err != nil {
			return err
		}
		matches := 0
		for _, e := range f.Entries() {
			for _, t := range args {
				if e.Matches(t) {
					matches++
					break
				}
			}
		}
		if matches == 0 {
			return fmt.Errorf("no entries match: %v", args)
		}
		if !confirm(fmt.Sprintf("Remove %d entr%s matching %v?", matches, plural(matches, "y", "ies"), args)) {
			return ErrCanceled
		}
		n := f.Remove(args)
		bak, err := saveFile(f)
		if err != nil {
			return err
		}
		Printf("removed: %d\n", n)
		if bak != "" {
			Printf("backup: %s\n", bak)
		}
		return nil
	},
}

func plural(n int, singular, pluralStr string) string {
	if n == 1 {
		return singular
	}
	return pluralStr
}

func init() {
	rootCmd.AddCommand(rmCmd)
}
