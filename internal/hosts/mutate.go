package hosts

import (
	"fmt"
	"net"
	"strings"
)

// Add appends a new entry. Behavior:
//   - If an existing enabled entry maps the exact same IP to the same host, returns ErrAlreadyExists.
//   - If an existing entry maps the host to a DIFFERENT IP and force=false, returns ErrConflict.
//   - With force=true, disables any conflicting entries before adding.
func (f *File) Add(ip string, hostnames []string, comment string, force bool) error {
	if net.ParseIP(stripZoneID(ip)) == nil {
		return fmt.Errorf("invalid IP: %q", ip)
	}
	if len(hostnames) == 0 {
		return fmt.Errorf("at least one hostname is required")
	}
	for _, h := range hostnames {
		if strings.ContainsAny(h, " \t#") || h == "" {
			return fmt.Errorf("invalid hostname: %q", h)
		}
	}

	var conflicts []*Entry
	for _, e := range f.Entries() {
		if !e.Enabled {
			continue
		}
		for _, h := range hostnames {
			if e.HasHost(h) {
				if e.IP == ip {
					return fmt.Errorf("entry already exists: %s %s", ip, h)
				}
				conflicts = append(conflicts, e)
			}
		}
	}
	if len(conflicts) > 0 && !force {
		names := make([]string, 0, len(conflicts))
		for _, c := range conflicts {
			names = append(names, fmt.Sprintf("%s → %s", strings.Join(c.Hostnames, ","), c.IP))
		}
		return fmt.Errorf("conflict with existing entries (use --force to override): %s", strings.Join(names, "; "))
	}
	for _, c := range conflicts {
		c.Enabled = false
		c.Invalidate()
	}
	f.Lines = append(f.Lines, NewEntry(ip, hostnames, comment, true))
	return nil
}

// Remove deletes every entry matching any of the given terms (hostname or IP, case-insensitive).
// Returns the count removed.
func (f *File) Remove(terms []string) int {
	if len(terms) == 0 {
		return 0
	}
	kept := make([]Line, 0, len(f.Lines))
	removed := 0
	for _, l := range f.Lines {
		e, ok := l.(*Entry)
		if !ok {
			kept = append(kept, l)
			continue
		}
		matched := false
		for _, t := range terms {
			if e.Matches(t) {
				matched = true
				break
			}
		}
		if matched {
			removed++
			continue
		}
		kept = append(kept, l)
	}
	f.Lines = kept
	return removed
}

// SetEnabled toggles the enabled state of every entry matching any of the hostnames.
// Returns the count affected.
func (f *File) SetEnabled(hostnames []string, enabled bool) int {
	changed := 0
	for _, e := range f.Entries() {
		for _, h := range hostnames {
			if e.HasHost(h) && e.Enabled != enabled {
				e.Enabled = enabled
				e.Invalidate()
				changed++
				break
			}
		}
	}
	return changed
}

// Search returns entries whose IP, hostnames, or comment contain the substring (case-insensitive).
func (f *File) Search(term string) []*Entry {
	t := strings.ToLower(term)
	var out []*Entry
	for _, e := range f.Entries() {
		if strings.Contains(strings.ToLower(e.IP), t) ||
			strings.Contains(strings.ToLower(e.InlineComment), t) {
			out = append(out, e)
			continue
		}
		for _, h := range e.Hostnames {
			if strings.Contains(strings.ToLower(h), t) {
				out = append(out, e)
				break
			}
		}
	}
	return out
}
