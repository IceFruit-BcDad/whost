package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"whost/internal/hosts"
)

// EntryJSON is the wire format for --json.
type EntryJSON struct {
	Enabled   bool     `json:"enabled"`
	IP        string   `json:"ip"`
	Hostnames []string `json:"hostnames"`
	Comment   string   `json:"comment,omitempty"`
}

// PrintEntries writes entries either as a table or JSON.
func PrintEntries(w io.Writer, entries []*hosts.Entry, asJSON bool) error {
	if asJSON {
		out := make([]EntryJSON, 0, len(entries))
		for _, e := range entries {
			out = append(out, EntryJSON{
				Enabled:   e.Enabled,
				IP:        e.IP,
				Hostnames: e.Hostnames,
				Comment:   e.InlineComment,
			})
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}

	if len(entries) == 0 {
		fmt.Fprintln(w, "(no entries)")
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "STATUS\tIP\tHOSTNAMES\tCOMMENT")
	for _, e := range entries {
		status := "on"
		if !e.Enabled {
			status = "off"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n",
			status, e.IP, strings.Join(e.Hostnames, ", "), e.InlineComment)
	}
	return tw.Flush()
}
