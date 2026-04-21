package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"whost/internal/hosts"
	"whost/internal/ui"
)

var (
	flagListFilter   string
	flagListEnabled  bool
	flagListDisabled bool
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List hosts entries",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := loadFile()
		if err != nil {
			return err
		}
		entries := filterEntries(f.Entries(), flagListFilter, flagListEnabled, flagListDisabled)
		return ui.PrintEntries(Stdout(), entries, flagJSON)
	},
}

func filterEntries(in []*hosts.Entry, term string, enabledOnly, disabledOnly bool) []*hosts.Entry {
	out := make([]*hosts.Entry, 0, len(in))
	t := strings.ToLower(term)
	for _, e := range in {
		if enabledOnly && !e.Enabled {
			continue
		}
		if disabledOnly && e.Enabled {
			continue
		}
		if term != "" {
			matched := strings.Contains(strings.ToLower(e.IP), t) ||
				strings.Contains(strings.ToLower(e.InlineComment), t)
			if !matched {
				for _, h := range e.Hostnames {
					if strings.Contains(strings.ToLower(h), t) {
						matched = true
						break
					}
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, e)
	}
	return out
}

func init() {
	listCmd.Flags().StringVar(&flagListFilter, "filter", "", "substring filter (IP, host, or comment)")
	listCmd.Flags().BoolVar(&flagListEnabled, "enabled-only", false, "show only enabled entries")
	listCmd.Flags().BoolVar(&flagListDisabled, "disabled-only", false, "show only disabled entries")
	rootCmd.AddCommand(listCmd)
}
