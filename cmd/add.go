package cmd

import (
	"github.com/spf13/cobra"
)

var (
	flagAddComment string
	flagAddForce   bool
)

var addCmd = &cobra.Command{
	Use:   "add <IP> <HOST> [HOST...]",
	Short: "Add a new hosts entry",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := ensureElevated(); err != nil {
			return err
		}
		f, err := loadFile()
		if err != nil {
			return err
		}
		ip, hostnames := args[0], args[1:]
		if err := f.Add(ip, hostnames, flagAddComment, flagAddForce); err != nil {
			return err
		}
		bak, err := saveFile(f)
		if err != nil {
			return err
		}
		Printf("added: %s -> %v\n", ip, hostnames)
		if bak != "" {
			Printf("backup: %s\n", bak)
		}
		return nil
	},
}

func init() {
	addCmd.Flags().StringVarP(&flagAddComment, "comment", "c", "", "inline comment for the entry")
	addCmd.Flags().BoolVar(&flagAddForce, "force", false, "disable existing conflicting entries")
	rootCmd.AddCommand(addCmd)
}
