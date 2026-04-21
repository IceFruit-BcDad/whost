package hosts

import (
	"io"
	"os"
	"strings"
)

// Render serializes the file, using each line's Raw() when still valid
// and re-rendering Entry fields otherwise.
func (f *File) Render() []byte {
	var sb strings.Builder
	if f.HasBOM {
		sb.Write(bom)
	}
	le := f.LineEnding
	if le == "" {
		le = "\r\n"
	}
	for i, l := range f.Lines {
		sb.WriteString(renderLine(l))
		if i < len(f.Lines)-1 {
			sb.WriteString(le)
		}
	}
	// Trailing newline if original had lines — keeps diff tools happy.
	if len(f.Lines) > 0 {
		sb.WriteString(le)
	}
	return []byte(sb.String())
}

func renderLine(l Line) string {
	if r := l.Raw(); r != "" {
		return r
	}
	e, ok := l.(*Entry)
	if !ok {
		return ""
	}
	var sb strings.Builder
	if !e.Enabled {
		sb.WriteString("# ")
	}
	sb.WriteString(e.IP)
	for _, h := range e.Hostnames {
		sb.WriteString(" ")
		sb.WriteString(h)
	}
	if e.InlineComment != "" {
		sb.WriteString(" # ")
		sb.WriteString(e.InlineComment)
	}
	return sb.String()
}

// Write serializes to w.
func (f *File) Write(w io.Writer) error {
	_, err := w.Write(f.Render())
	return err
}

// WriteFile atomically writes to path: temp file + rename.
func (f *File) WriteFile(path string) error {
	tmp, err := os.CreateTemp(pathDir(path), ".whost-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(f.Render()); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, path)
}

func pathDir(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[:i]
		}
	}
	return "."
}
