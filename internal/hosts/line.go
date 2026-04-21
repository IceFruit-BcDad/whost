package hosts

import "strings"

// Line is one logical line of a hosts file.
// Implementations preserve the original raw text so untouched lines
// round-trip byte-for-byte through parse → write.
type Line interface {
	Raw() string
	isLine()
}

// Entry is a host-to-IP mapping, possibly disabled (leading #).
type Entry struct {
	Enabled       bool
	IP            string
	Hostnames     []string
	InlineComment string
	raw           string
}

// NewEntry builds a fresh Entry with no preserved raw form,
// forcing the writer to re-render it.
func NewEntry(ip string, hostnames []string, comment string, enabled bool) *Entry {
	return &Entry{Enabled: enabled, IP: ip, Hostnames: hostnames, InlineComment: comment}
}

func (e *Entry) Raw() string { return e.raw }
func (e *Entry) isLine()     {}

func (e *Entry) HasHost(host string) bool {
	host = strings.ToLower(host)
	for _, h := range e.Hostnames {
		if strings.ToLower(h) == host {
			return true
		}
	}
	return false
}

// Matches returns true if the entry matches by hostname or IP (case-insensitive).
func (e *Entry) Matches(term string) bool {
	t := strings.ToLower(term)
	if strings.ToLower(e.IP) == t {
		return true
	}
	return e.HasHost(term)
}

// Invalidate clears the cached raw form so the writer re-renders the line
// from the struct fields. Call after mutating any field.
func (e *Entry) Invalidate() { e.raw = "" }

// CommentLine is a full-line comment that does NOT represent a disabled entry.
type CommentLine struct{ raw string }

func (c *CommentLine) Raw() string { return c.raw }
func (c *CommentLine) isLine()     {}

// BlankLine is a blank or whitespace-only line.
type BlankLine struct{ raw string }

func (b *BlankLine) Raw() string { return b.raw }
func (b *BlankLine) isLine()     {}

// File is a parsed hosts file with preserved structure.
type File struct {
	Lines      []Line
	LineEnding string // "\r\n" or "\n"
	HasBOM     bool
}

// Entries returns only the Entry lines.
func (f *File) Entries() []*Entry {
	out := make([]*Entry, 0, len(f.Lines))
	for _, l := range f.Lines {
		if e, ok := l.(*Entry); ok {
			out = append(out, e)
		}
	}
	return out
}
