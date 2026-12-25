package store

import (
	"path/filepath"
	"testing"
)

func TestOpenKeepsDataAcrossRestarts(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "test.db")

	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := New(db).CreateMonitor(ctx, CreateMonitorParams{
		Name: "Example", URL: "https://example.com", IntervalSeconds: 60,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(ctx, path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db.Close()

	got, err := New(db).GetMonitor(ctx, want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestOpenRejectsNewerDatabase(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "test.db")

	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA user_version = 9999"); err != nil {
		t.Fatal(err)
	}
	db.Close()

	if db, err := Open(ctx, path); err == nil {
		db.Close()
		t.Fatal("expected an error for a database from a newer build")
	}
}
