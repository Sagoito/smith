package session

import (
	"context"
	"os"
	"testing"
	"time"

	"smith/internal/process"
)

func TestEventRecoveryAndStop(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	r, err := New(time.Now(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	r.Story = "first"
	if err := r.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(r.path()); err != nil {
		t.Fatal(err)
	}
	got, err := Wake(r.ID)
	if err != nil || got.Story != "first" {
		t.Fatal(got, err)
	}
	if err := got.Record("intent", "sleep"); err != nil {
		t.Fatal(err)
	}
	page, err := GetEvents(r.ID, 1, 1)
	if err != nil || len(page) != 1 || page[0].Seq != 2 || page[0].Kind != "intent" {
		t.Fatal(page, err)
	}
	ctx, closeWatch, err := got.Watch(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer closeWatch()
	done := make(chan error, 1)
	go func() { _, err := process.Exec(ctx, "", "sh", "-c", "sleep 20 & wait"); done <- err }()
	time.Sleep(100 * time.Millisecond)
	if err := Stop(r.ID); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("process group still running")
	}
	if _, err := Wake(r.ID); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestConcurrentAppend(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	r, err := New(time.Now(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Trigger(); err != nil {
		t.Fatal(err)
	}
	const clients = 8
	results := make(chan error, clients)
	for i := range clients {
		go func() { results <- r.Record("intent", i) }()
	}
	for range clients {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	events, err := GetEvents(r.ID, 0, 100)
	if err != nil || len(events) != clients+1 {
		t.Fatal(err, events)
	}
	for i, e := range events {
		if e.Seq != int64(i+1) || e.SessionID != r.ID {
			t.Fatal(e)
		}
	}
	db, err := journal(r.Dir(), false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, stmt := range []string{"DELETE FROM session_events", "UPDATE session_events SET kind='forged'"} {
		if _, err := db.Exec(stmt); err == nil {
			t.Fatal(stmt)
		}
	}
	if err := Stop(r.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.Record("intent", "more"); err != context.Canceled {
		t.Fatal(err)
	}
	if err := r.Save(); err != nil {
		t.Fatal(err)
	}
	saved, err := Show(r.ID)
	if err != nil || saved.Outcome != "interrupted" {
		t.Fatal(saved, err)
	}
}
