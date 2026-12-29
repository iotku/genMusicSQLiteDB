package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRelativePathsAcrossScans(t *testing.T) {
	oldPrefix, oldTrim := prefix, trimStr
	oldProcessed, oldErrors, oldRemoved := processednum, errorednum, removednum
	t.Cleanup(func() {
		prefix, trimStr = oldPrefix, oldTrim
		processednum, errorednum, removednum = oldProcessed, oldErrors, oldRemoved
	})
	root := t.TempDir()
	prefix, trimStr = "", root+string(filepath.Separator)
	if err := os.Mkdir(filepath.Join(root, "artist"), 0755); err != nil {
		t.Fatal(err)
	}
	// A metadata-only ID3v1 fixture.
	tag := make([]byte, 128)
	copy(tag, "TAGExample")
	tx, db := InitDB(filepath.Join(t.TempDir(), "test.db"), "music", "artist", "album", "title")
	defer db.Close()
	for i, name := range []string{"first.mp3", "second.mp3"} {
		rel := filepath.Join("artist", name)
		if err := os.WriteFile(filepath.Join(root, rel), tag, 0600); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			fullScan(root, tx)
		} else {
			next, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			tx = next
			compareDatabase(root, db, tx)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM music WHERE path = ?", rel).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("expected one entry for %q, got %v", rel, loadOldFilesList(db))
		}
	}
}
