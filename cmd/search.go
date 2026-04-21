package cmd

import (
	"regexp"

	"github.com/spf13/cobra"

	"whost/internal/hosts"
	"whost/internal/ui"
)

var flagSearchRegex bool

var searchCmd = &cobra.Command{
	Use:     "search <TERM>",
	Aliases: []string{"grep", "find"},
	Short:   "Search hosts entries by substring or regex",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := loadFile()
		if err != nil {
			return err
		}
		term := args[0]
		var matches []*hosts.Entry
		if flagSearchRegex {
			re, err := regexp.Compile("(?i)" + term)
			if err != nil {
				return err
			}
			for _, e := range f.Entries() {
				if re.MatchString(e.IP) || re.MatchString(e.InlineComment) {
					matches = append(matches, e)
					continue
				}
				for _, h := range e.Hostnames {
					if re.MatchString(h) {
						matches = append(matches, e)
						break
					}
				}
			}
		} else {
			matches = f.Search(term)
		}
		return ui.PrintEntries(Stdout(), matches, flagJSON)
	},
}

func init() {
	searchCmd.Flags().BoolVar(&flagSearchRegex, "regex", false, "treat TERM as a regular expression (case-insensitive)")
	rootCmd.AddCommand(searchCmd)
}
