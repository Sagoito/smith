package session

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"syscall"
	"time"

	_ "modernc.org/sqlite"
)

// Each run has its own journal outside the writable candidate directory.
const schema = `CREATE TABLE IF NOT EXISTS session_events(
 id INTEGER PRIMARY KEY, session_id TEXT NOT NULL, seq INTEGER NOT NULL,
 kind TEXT NOT NULL, payload_json TEXT NOT NULL, created_at TEXT NOT NULL,
 UNIQUE(session_id,seq));
 CREATE INDEX IF NOT EXISTS by_kind ON session_events(session_id,kind,seq);
 CREATE TRIGGER IF NOT EXISTS immutable_update BEFORE UPDATE ON session_events
 BEGIN SELECT RAISE(ABORT,'append only'); END;
 CREATE TRIGGER IF NOT EXISTS immutable_delete BEFORE DELETE ON session_events
 BEGIN SELECT RAISE(ABORT,'append only'); END;`

type Event struct {
	ID        int64           `json:"id"`
	SessionID string          `json:"session_id"`
	Seq       int64           `json:"seq"`
	Kind      string          `json:"kind"`
	Payload   json.RawMessage `json:"payload_json"`
	CreatedAt string          `json:"created_at"`
}

func journal(dir string, create bool) (*sql.DB, error) {
	name := filepath.Join(dir, "events.db")
	if !create {
		if _, err := os.Stat(name); err != nil {
			return nil, err
		}
	}
	u := url.URL{Scheme: "file", Path: name, RawQuery: "_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if create {
		if _, err := db.Exec(schema); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	return db, nil
}

// EmitEvent allocates the next position in the same write as the payload.
func EmitEvent(id string, event Event) error {
	dir, err := location(id)
	if err != nil {
		return err
	}
	if event.Kind == "" || !json.Valid(event.Payload) {
		return ErrInput
	}
	db, err := journal(dir, true)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	// Serialize the stop decision with dispatch. A worker cannot record
	// a fresh intent after cancellation, even between watcher polls.
	result, err := db.Exec(`INSERT INTO session_events(session_id,seq,kind,payload_json,created_at)
 SELECT ?1,coalesce(max(seq),0)+1,?2,?3,?4 FROM session_events WHERE session_id=?1
 HAVING (?2 NOT IN ('intent','stop') OR NOT EXISTS (
   SELECT 1 FROM session_events WHERE session_id=?1 AND kind='stop'))
 AND (?2!='stop' OR (SELECT json_extract(payload_json,'$.Outcome') FROM session_events
   WHERE session_id=?1 AND kind IN ('state','trigger') ORDER BY seq DESC LIMIT 1)='running')`,
		id, event.Kind, string(event.Payload), time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return context.Canceled
	}
	return err
}

func (r *Report) Record(kind string, value any) error {
	// In-memory reports have no journal.
	if r.dir == "" {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return EmitEvent(r.ID, Event{Kind: kind, Payload: data})
}

// GetEvents reads positions strictly after cursor. Zero starts at the beginning.
func GetEvents(id string, cursor int64, limit int) ([]Event, error) {
	if cursor < 0 || limit < 1 || limit > 1000 {
		return nil, ErrInput
	}
	dir, err := location(id)
	if err != nil {
		return nil, err
	}
	db, err := journal(dir, false)
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()
	rows, err := db.Query("SELECT id,seq,kind,payload_json,created_at FROM session_events WHERE session_id=? AND seq>? ORDER BY seq LIMIT ?", id, cursor, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Event
	for rows.Next() {
		e := Event{SessionID: id}
		var data string
		if err := rows.Scan(&e.ID, &e.Seq, &e.Kind, &data, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(data)
		out = append(out, e)
	}
	return out, rows.Err()
}

func latest(dir, id string) ([]byte, int64, error) {
	db, err := journal(dir, false)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = db.Close() }()
	var data []byte
	var cursor int64
	err = db.QueryRow(`SELECT CASE WHEN EXISTS(
 SELECT 1 FROM session_events WHERE session_id=?1 AND kind='stop')
 THEN json_set(payload_json,'$.Outcome','interrupted','$.Reason',
   CASE json_extract(payload_json,'$.LastStage')
     WHEN 'setup' THEN 'stopped during setup'
     WHEN 'baseline' THEN 'stopped during baseline[1]'
     ELSE 'stopped' END)
 ELSE payload_json END, (SELECT max(seq) FROM session_events WHERE session_id=?1)
 FROM session_events WHERE session_id=?1
 AND kind IN ('state','trigger') ORDER BY seq DESC LIMIT 1`, id).Scan(&data, &cursor)
	return data, cursor, err
}

func stopped(db *sql.DB, id string) error {
	var stop bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM session_events WHERE session_id=? AND kind='stop')", id).Scan(&stop); err != nil {
		return err
	}
	if stop {
		return context.Canceled
	}
	return nil
}

// Wake restores the last committed checkpoint without replaying prior side effects.
func Wake(id string) (*Report, error) {
	r, err := Show(id)
	if err != nil {
		return nil, err
	}
	db, err := journal(r.dir, false)
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()
	if err := stopped(db, id); err != nil {
		return nil, err
	}
	if r.Outcome != "running" {
		return nil, fmt.Errorf("run is %s", r.Outcome)
	}
	return r, nil
}

// Stop never takes the worker lock or enters the step queue.
func Stop(id string) error {
	return EmitEvent(id, Event{Kind: "stop", Payload: json.RawMessage("null")})
}

// Watch observes cancellation from any process, including a restarted daemon.
func (r *Report) Watch(parent context.Context) (context.Context, func(), error) {
	db, err := journal(r.dir, true)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	if stopped(db, r.ID) != nil {
		cancel()
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { _ = db.Close() }()
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if stopped(db, r.ID) != nil {
					cancel()
					return
				}
			}
		}
	}()
	return ctx, func() { cancel(); <-done }, nil
}

// WithWorker serializes workers across daemon restarts. Stop bypasses this lock.
func WithWorker(id string, fn func(*Report) error) error {
	dir, err := location(id)
	if err != nil {
		return err
	}
	lock, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	r, err := Wake(id)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	if err != nil {
		return err
	}
	if !r.Unattended || r.Delivery == nil {
		return ErrInput
	}
	// Anchor the new worker to the exact committed prefix it observed.
	if err := r.Record("wake", r.cursor); err != nil {
		return err
	}
	return fn(r)
}

// PendingRuns enumerates only daemon-owned runs for this checkout.
func PendingRuns(root string) ([]string, error) {
	dir, err := runDir("")
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if !e.IsDir() || !validID.MatchString(e.Name()) {
			continue
		}
		r, err := Show(e.Name())
		if err == nil && r.Unattended && r.Outcome == "running" && r.Workspace == root {
			ids = append(ids, r.ID)
		}
	}
	return ids, nil
}
