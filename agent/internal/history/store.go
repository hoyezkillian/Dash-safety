// Package history garde les événements de sécurité dans une base SQLite,
// pour pouvoir remonter plus loin que les 24 h lues dans le journal du système.
//
// SQLite = une base de données dans un simple fichier (history.db), sans serveur
// à installer. On utilise modernc.org/sqlite, écrit en Go pur : le .exe reste
// un binaire unique, sans DLL à côté.
package history

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // le "_" enregistre le pilote "sqlite" auprès de database/sql

	"github.com/hoyezkillian/dash-safety/agent/internal/security"
)

// Retention : durée de conservation des événements.
const Retention = 90 * 24 * time.Hour

type Store struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS events (
	id         TEXT NOT NULL,
	machine_id TEXT NOT NULL,
	time       INTEGER NOT NULL, -- secondes depuis 1970 (UTC)
	kind       TEXT NOT NULL,
	severity   TEXT NOT NULL,
	source_ip  TEXT NOT NULL DEFAULT '',
	user       TEXT NOT NULL DEFAULT '',
	method     TEXT NOT NULL DEFAULT '',
	message    TEXT NOT NULL,
	PRIMARY KEY (machine_id, id)
);
CREATE INDEX IF NOT EXISTS events_time ON events (machine_id, time DESC);
`

// Open ouvre (ou crée) la base. Le fichier n'est lisible que par toi (0600).
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600); err == nil {
		f.Close()
	} else {
		return nil, err
	}
	// WAL : lectures et écritures en même temps sans se bloquer ; busy_timeout : patienter plutôt qu'échouer.
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite n'aime pas plusieurs écrivains : une connexion suffit
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Add enregistre les événements et renvoie ceux qui étaient nouveaux
// (déjà connus = ignorés grâce à la clé primaire machine_id + id).
func (s *Store) Add(ctx context.Context, events []security.Event) ([]security.Event, error) {
	if len(events) == 0 {
		return nil, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() // sans effet si Commit a réussi

	stmt, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO events
		(id, machine_id, time, kind, severity, source_ip, user, method, message)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	var added []security.Event
	for _, e := range events {
		if e.ID == "" {
			return nil, errors.New("history: event without id")
		}
		res, err := stmt.ExecContext(ctx, e.ID, e.MachineID, e.Time.Unix(), e.Kind, e.Severity, e.SourceIP, e.User, e.Method, e.Message)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			added = append(added, e)
		}
	}
	return added, tx.Commit()
}

// List renvoie les événements d'une machine depuis `since`, du plus récent au plus ancien.
func (s *Store) List(ctx context.Context, machineID string, since time.Time, limit int) ([]security.Event, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, machine_id, time, kind, severity, source_ip, user, method, message
		FROM events WHERE machine_id = ? AND time >= ? ORDER BY time DESC, id LIMIT ?`, machineID, since.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []security.Event{}
	for rows.Next() {
		var e security.Event
		var t int64
		if err := rows.Scan(&e.ID, &e.MachineID, &t, &e.Kind, &e.Severity, &e.SourceIP, &e.User, &e.Method, &e.Message); err != nil {
			return nil, err
		}
		e.Time = time.Unix(t, 0).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// Prune efface les événements plus vieux que `before`.
func (s *Store) Prune(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM events WHERE time < ?`, before.Unix())
	return err
}
