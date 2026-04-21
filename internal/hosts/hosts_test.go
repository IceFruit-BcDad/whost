package hosts

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseRoundTrip(t *testing.T) {
	cases := map[string]string{
		"simple-lf":               "127.0.0.1 localhost\n",
		"crlf":                    "127.0.0.1 localhost\r\n::1 localhost\r\n",
		"bom":                     "\uFEFF# comment\r\n127.0.0.1 localhost\r\n",
		"tabs":                    "127.0.0.1\tlocalhost\n",
		"inline-comment":          "10.0.0.1 foo.local # dev\n",
		"disabled":                "# 10.0.0.1 foo.local\n10.0.0.2 bar.local\n",
		"ipv6-zone":               "fe80::1%eth0 linklocal\n",
		"blank-lines":             "\n# header\n\n127.0.0.1 localhost\n\n",
		"false-positive-disabled": "# TODO 127.0.0.1 example.com\n",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			f := ParseBytes([]byte(in))
			out := f.Render()
			if string(out) != in {
				t.Errorf("round-trip mismatch\ninput:  %q\noutput: %q", in, string(out))
			}
		})
	}
}

func TestParseFalsePositiveDisabled(t *testing.T) {
	f := ParseBytes([]byte("# TODO 127.0.0.1 example.com\n"))
	if len(f.Entries()) != 0 {
		t.Fatalf("expected no entries, got %d", len(f.Entries()))
	}
}

func TestParseDisabledEntry(t *testing.T) {
	f := ParseBytes([]byte("# 10.0.0.1 foo.local\n"))
	es := f.Entries()
	if len(es) != 1 || es[0].Enabled || es[0].IP != "10.0.0.1" {
		t.Fatalf("expected single disabled entry, got %+v", es)
	}
}

func TestParseLineEndingDetection(t *testing.T) {
	f := ParseBytes([]byte("a\nb\n"))
	if f.LineEnding != "\n" {
		t.Errorf("expected LF, got %q", f.LineEnding)
	}
	f = ParseBytes([]byte("a\r\nb\r\n"))
	if f.LineEnding != "\r\n" {
		t.Errorf("expected CRLF, got %q", f.LineEnding)
	}
}

func TestAddRemoveToggle(t *testing.T) {
	src := "127.0.0.1 localhost\n"
	f := ParseBytes([]byte(src))

	if err := f.Add("10.0.0.1", []string{"foo.local"}, "dev", false); err != nil {
		t.Fatal(err)
	}
	if n := len(f.Entries()); n != 2 {
		t.Fatalf("after add: want 2 entries, got %d", n)
	}

	if err := f.Add("10.0.0.1", []string{"foo.local"}, "dev", false); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := f.Add("10.0.0.99", []string{"foo.local"}, "", false); err == nil {
		t.Fatal("expected conflict error")
	}
	if err := f.Add("10.0.0.99", []string{"foo.local"}, "", true); err != nil {
		t.Fatalf("force add failed: %v", err)
	}

	// Old conflict should now be disabled.
	hadDisabled := false
	for _, e := range f.Entries() {
		if e.IP == "10.0.0.1" && !e.Enabled {
			hadDisabled = true
		}
	}
	if !hadDisabled {
		t.Fatal("expected old conflicting entry to be disabled")
	}

	// Toggle.
	if n := f.SetEnabled([]string{"foo.local"}, false); n < 1 {
		t.Fatal("expected SetEnabled to disable at least one")
	}

	if n := f.Remove([]string{"foo.local"}); n < 1 {
		t.Fatal("expected Remove to delete ≥1")
	}
	if n := f.Remove([]string{"foo.local"}); n != 0 {
		t.Fatalf("second Remove should find nothing, got %d", n)
	}
}

func TestCaseInsensitiveHostMatch(t *testing.T) {
	f := ParseBytes([]byte("127.0.0.1 FoO.Local\n"))
	if n := f.Remove([]string{"foo.local"}); n != 1 {
		t.Fatalf("case-insensitive remove failed: n=%d", n)
	}
}

func TestWriteAtomic(t *testing.T) {
	f := ParseBytes([]byte("127.0.0.1 a\n"))
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "127.0.0.1 a") {
		t.Fatalf("write lost content: %q", buf.String())
	}
}

func TestSearch(t *testing.T) {
	f := ParseBytes([]byte("127.0.0.1 alpha.dev\n10.0.0.1 beta.prod # note\n"))
	if len(f.Search("alpha")) != 1 {
		t.Error("search hostname failed")
	}
	if len(f.Search("note")) != 1 {
		t.Error("search comment failed")
	}
	if len(f.Search("10.0")) != 1 {
		t.Error("search ip failed")
	}
	if len(f.Search("zzzz")) != 0 {
		t.Error("search should return empty for miss")
	}
}
