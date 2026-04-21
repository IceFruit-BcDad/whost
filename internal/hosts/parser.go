package hosts

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"os"
	"strings"
)

var bom = []byte{0xEF, 0xBB, 0xBF}

// Parse reads a hosts file from r, preserving CRLF/LF line endings and BOM.
func Parse(r io.Reader) (*File, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParseBytes(data), nil
}

// ParseFile parses the hosts file at path.
func ParseFile(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseBytes(data), nil
}

// ParseBytes parses raw bytes, detecting BOM and dominant line ending.
func ParseBytes(data []byte) *File {
	f := &File{LineEnding: "\r\n"}
	if bytes.HasPrefix(data, bom) {
		f.HasBOM = true
		data = data[len(bom):]
	}
	if crlf, lf := bytes.Count(data, []byte("\r\n")), bytes.Count(data, []byte("\n"))-bytes.Count(data, []byte("\r\n")); lf > crlf {
		f.LineEnding = "\n"
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		f.Lines = append(f.Lines, parseLine(scanner.Text()))
	}
	return f
}

func parseLine(raw string) Line {
	trim := strings.TrimSpace(raw)
	if trim == "" {
		return &BlankLine{raw: raw}
	}

	disabled := false
	body := trim
	if strings.HasPrefix(body, "#") {
		disabled = true
		body = strings.TrimSpace(strings.TrimPrefix(body, "#"))
		if body == "" {
			return &CommentLine{raw: raw}
		}
	}

	// Split off inline comment.
	inline := ""
	if i := strings.Index(body, "#"); i >= 0 {
		inline = strings.TrimSpace(body[i+1:])
		body = strings.TrimSpace(body[:i])
	}

	fields := strings.Fields(body)
	if len(fields) < 2 {
		// Not a valid entry. A "#"-prefixed line without IP+host is a plain comment.
		if disabled {
			return &CommentLine{raw: raw}
		}
		return &CommentLine{raw: raw}
	}
	if net.ParseIP(stripZoneID(fields[0])) == nil {
		// First token isn't an IP → plain comment (handles "# TODO 127.0.0.1 ...").
		return &CommentLine{raw: raw}
	}

	return &Entry{
		Enabled:       !disabled,
		IP:            fields[0],
		Hostnames:     append([]string(nil), fields[1:]...),
		InlineComment: inline,
		raw:           raw,
	}
}

// stripZoneID removes a "%zone" suffix for IPv6 link-local addresses so net.ParseIP accepts them.
func stripZoneID(ip string) string {
	if i := strings.Index(ip, "%"); i >= 0 {
		return ip[:i]
	}
	return ip
}
