package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSnapshotAndList(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WHOST_BACKUP_DIR", dir)

	src := filepath.Join(dir, "src-hosts")
	if err := os.WriteFile(src, []byte("127.0.0.1 test\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	first, err := Snapshot(src)
	if err != nil || first == "" {
		t.Fatalf("first snapshot failed: %v path=%q", err, first)
	}
	time.Sleep(time.Second + 50*time.Millisecond)
	second, err := Snapshot(src)
	if err != nil || second == "" {
		t.Fatalf("second snapshot failed: %v", err)
	}
	if first == second {
		t.Fatal("two snapshots same timestamp")
	}

	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("want 2 entries, got %d", len(entries))
	}
	if !entries[0].When.After(entries[1].When) {
		t.Error("expected newest-first ordering")
	}
}

func TestRotate(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WHOST_BACKUP_DIR", dir)

	src := filepath.Join(dir, "src")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Create 5 backups with distinct timestamps.
	for i := 0; i < 5; i++ {
		if _, err := Snapshot(src); err != nil {
			t.Fatal(err)
		}
		time.Sleep(1100 * time.Millisecond)
	}

	if err := Rotate(2); err != nil {
		t.Fatal(err)
	}
	entries, _ := List()
	if len(entries) != 2 {
		t.Fatalf("rotate kept %d, want 2", len(entries))
	}
}

func TestRestoreTakesPreRestoreSnapshot(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WHOST_BACKUP_DIR", dir)

	src := filepath.Join(dir, "hosts-current")
	if err := os.WriteFile(src, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	backupPath, err := Snapshot(src)
	if err != nil {
		t.Fatal(err)
	}
	// Mutate current.
	if err := os.WriteFile(src, []byte("modified\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)
	// Restore should write a pre-restore snapshot first.
	if err := Restore(backupPath, src); err != nil {
		t.Fatal(err)
	}
	entries, _ := List()
	if len(entries) != 2 {
		t.Fatalf("expected 2 backups post-restore, got %d", len(entries))
	}
	// Verify restored content.
	got, _ := os.ReadFile(src)
	if string(got) != "original\n" {
		t.Fatalf("restore produced %q", got)
	}
}
