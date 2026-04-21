package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"whost/internal/backup"
)

var (
	flagRestoreLatest bool
	flagPruneKeep     int
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Manage backups of the hosts file",
}

var backupListCmd = &cobra.Command{
	Use:   "list",
	Short: "List existing backups",
	RunE: func(cmd *cobra.Command, args []string) error {
		entries, err := backup.List()
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			Printf("(no backups in %s)\n", backup.Dir())
			return nil
		}
		tw := tabwriter.NewWriter(Stdout(), 0, 2, 2, ' ', 0)
		fmt.Fprintln(tw, "NAME\tWHEN\tSIZE")
		for _, e := range entries {
			fmt.Fprintf(tw, "%s\t%s\t%d\n", e.Name, e.When.Format("2006-01-02 15:04:05"), e.Size)
		}
		return tw.Flush()
	},
}

var backupRestoreCmd = &cobra.Command{
	Use:   "restore [NAME]",
	Short: "Restore a backup to the hosts file",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := ensureElevated(); err != nil {
			return err
		}
		var src backup.Entry
		var err error
		switch {
		case flagRestoreLatest:
			src, err = backup.Latest()
		case len(args) == 1:
			src, err = backup.Find(args[0])
		default:
			return fmt.Errorf("specify --latest or a backup NAME")
		}
		if err != nil {
			return err
		}
		dst := hostsPath()
		if !confirm(fmt.Sprintf("Restore %s → %s?", src.Name, dst)) {
			return ErrCanceled
		}
		if err := backup.Restore(src.Path, dst); err != nil {
			return err
		}
		Printf("restored: %s\n", src.Name)
		return nil
	},
}

var backupPruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Remove old backups beyond the retention limit",
	RunE: func(cmd *cobra.Command, args []string) error {
		keep := flagPruneKeep
		if keep <= 0 {
			keep = backup.DefaultKeep
		}
		before, err := backup.List()
		if err != nil {
			return err
		}
		if err := backup.Rotate(keep); err != nil {
			return err
		}
		after, _ := backup.List()
		Printf("pruned: %d (kept %d)\n", len(before)-len(after), len(after))
		return nil
	},
}

func init() {
	backupRestoreCmd.Flags().BoolVar(&flagRestoreLatest, "latest", false, "restore the most recent backup")
	backupPruneCmd.Flags().IntVar(&flagPruneKeep, "keep", backup.DefaultKeep, "number of backups to retain")
	backupCmd.AddCommand(backupListCmd, backupRestoreCmd, backupPruneCmd)
	rootCmd.AddCommand(backupCmd)
}
