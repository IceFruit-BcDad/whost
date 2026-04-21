package backup

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	DefaultKeep = 10
	filePrefix  = "hosts."
	fileSuffix  = ".bak"
	timeLayout  = "20060102-150405.000"
)

// Dir returns the backup directory. Honors WHOST_BACKUP_DIR for tests,
// otherwise uses %ProgramData%\whost\backups (or /var/tmp/whost fallback).
func Dir() string {
	if p := os.Getenv("WHOST_BACKUP_DIR"); p != "" {
		return p
	}
	if pd := os.Getenv("ProgramData"); pd != "" {
		return filepath.Join(pd, "whost", "backups")
	}
	return filepath.Join(os.TempDir(), "whost", "backups")
}

// Snapshot copies src to a timestamped file in Dir() and returns the backup path.
// If src does not exist yet, this is a no-op and returns "".
func Snapshot(src string) (string, error) {
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create backup dir: %w", err)
	}
	name := fmt.Sprintf("%s%s%s", filePrefix, time.Now().Format(timeLayout), fileSuffix)
	dst := filepath.Join(dir, name)
	if err := copyFile(src, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// Rotate keeps the newest `keep` backups and deletes the rest.
func Rotate(keep int) error {
	if keep <= 0 {
		keep = DefaultKeep
	}
	entries, err := List()
	if err != nil || len(entries) <= keep {
		return err
	}
	for _, e := range entries[keep:] {
		if err := os.Remove(e.Path); err != nil {
			return err
		}
	}
	return nil
}

// Entry describes one backup file.
type Entry struct {
	Path string
	Name string
	When time.Time
	Size int64
}

// List returns all backups sorted newest-first.
func List() ([]Entry, error) {
	dir := Dir()
	files, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, fi := range files {
		name := fi.Name()
		if !strings.HasPrefix(name, filePrefix) || !strings.HasSuffix(name, fileSuffix) {
			continue
		}
		ts := strings.TrimSuffix(strings.TrimPrefix(name, filePrefix), fileSuffix)
		when, err := time.ParseInLocation(timeLayout, ts, time.Local)
		if err != nil {
			continue
		}
		info, err := fi.Info()
		if err != nil {
			continue
		}
		out = append(out, Entry{
			Path: filepath.Join(dir, name),
			Name: name,
			When: when,
			Size: info.Size(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].When.After(out[j].When) })
	return out, nil
}

// Restore copies backup at srcPath onto dst. A pre-restore snapshot of dst is taken first.
func Restore(srcPath, dst string) error {
	if _, err := os.Stat(srcPath); err != nil {
		return fmt.Errorf("backup not found: %w", err)
	}
	if _, err := Snapshot(dst); err != nil {
		return fmt.Errorf("pre-restore snapshot: %w", err)
	}
	return copyFile(srcPath, dst)
}

// Latest returns the most recent backup, or an error if none exists.
func Latest() (Entry, error) {
	entries, err := List()
	if err != nil {
		return Entry{}, err
	}
	if len(entries) == 0 {
		return Entry{}, fmt.Errorf("no backups in %s", Dir())
	}
	return entries[0], nil
}

// Find locates a backup by name (either "hosts.20260421-120000.bak" or just the timestamp).
func Find(name string) (Entry, error) {
	entries, err := List()
	if err != nil {
		return Entry{}, err
	}
	for _, e := range entries {
		if e.Name == name || strings.TrimSuffix(strings.TrimPrefix(e.Name, filePrefix), fileSuffix) == name {
			return e, nil
		}
	}
	return Entry{}, fmt.Errorf("backup not found: %s", name)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".whost-bak-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, dst)
}
