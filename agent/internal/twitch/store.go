package twitch

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/hoyezkillian/dash-safety/agent/internal/sqlitedb"
)

// Session : un live vu par l'agent (il note l'audience toutes les 2 minutes).
type Session struct {
	ID          string    `json:"id"`
	StartedAt   time.Time `json:"startedAt"`
	LastSeen    time.Time `json:"lastSeen"`
	Title       string    `json:"title"`
	GameName    string    `json:"gameName"`
	PeakViewers int       `json:"peakViewers"`
	AvgViewers  int       `json:"avgViewers"`
}

// Plan : un live prévu dans ton planning.
type Plan struct {
	ID              string    `json:"id"`
	Start           time.Time `json:"start"`
	DurationMinutes int       `json:"durationMinutes"`
	Title           string    `json:"title"`
	Game            string    `json:"game"`
	Notes           string    `json:"notes"`
}

// Idea : une idée de stream. Status : "idea", "planned" ou "done".
type Idea struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Notes     string    `json:"notes"`
	Tags      []string  `json:"tags"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

const schema = `
CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY, started_at INTEGER NOT NULL, last_seen INTEGER NOT NULL,
	title TEXT NOT NULL DEFAULT '', game TEXT NOT NULL DEFAULT '',
	peak INTEGER NOT NULL DEFAULT 0, viewer_sum INTEGER NOT NULL DEFAULT 0, samples INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS plans (
	id TEXT PRIMARY KEY, start INTEGER NOT NULL, minutes INTEGER NOT NULL,
	title TEXT NOT NULL, game TEXT NOT NULL DEFAULT '', notes TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS ideas (
	id TEXT PRIMARY KEY, title TEXT NOT NULL, notes TEXT NOT NULL DEFAULT '',
	tags TEXT NOT NULL DEFAULT '[]', status TEXT NOT NULL DEFAULT 'idea', created_at INTEGER NOT NULL
);
`

type Store struct{ db *sql.DB }

func OpenStore(path string) (*Store, error) {
	db, err := sqlitedb.Open(path, schema)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// RecordSample ajoute un relevé d'audience au live en cours (créé au premier relevé).
func (s *Store) RecordSample(ctx context.Context, st helixStream, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions (id, started_at, last_seen, title, game, peak, viewer_sum, samples)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1)
		ON CONFLICT(id) DO UPDATE SET last_seen = excluded.last_seen, title = excluded.title, game = excluded.game,
			peak = MAX(peak, excluded.peak), viewer_sum = viewer_sum + excluded.viewer_sum, samples = samples + 1`,
		st.ID, st.StartedAt.Unix(), at.Unix(), st.Title, st.GameName, st.ViewerCount, st.ViewerCount)
	return err
}

func (s *Store) Sessions(ctx context.Context, limit int) ([]Session, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, started_at, last_seen, title, game, peak, viewer_sum, samples
		FROM sessions ORDER BY started_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Session{}
	for rows.Next() {
		var x Session
		var start, last, sum, n int64
		if err := rows.Scan(&x.ID, &start, &last, &x.Title, &x.GameName, &x.PeakViewers, &sum, &n); err != nil {
			return nil, err
		}
		x.StartedAt, x.LastSeen = time.Unix(start, 0).UTC(), time.Unix(last, 0).UTC()
		if n > 0 {
			x.AvgViewers = int((sum + n/2) / n)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *Store) Plans(ctx context.Context, from time.Time) ([]Plan, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, start, minutes, title, game, notes FROM plans WHERE start >= ? ORDER BY start`, from.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Plan{}
	for rows.Next() {
		var p Plan
		var start int64
		if err := rows.Scan(&p.ID, &start, &p.DurationMinutes, &p.Title, &p.Game, &p.Notes); err != nil {
			return nil, err
		}
		p.Start = time.Unix(start, 0).UTC()
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) AddPlan(ctx context.Context, p Plan) (Plan, error) {
	p.ID = newID()
	_, err := s.db.ExecContext(ctx, `INSERT INTO plans (id, start, minutes, title, game, notes) VALUES (?, ?, ?, ?, ?, ?)`,
		p.ID, p.Start.Unix(), p.DurationMinutes, p.Title, p.Game, p.Notes)
	return p, err
}

func (s *Store) Ideas(ctx context.Context) ([]Idea, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, title, notes, tags, status, created_at FROM ideas
		ORDER BY CASE status WHEN 'planned' THEN 0 WHEN 'idea' THEN 1 ELSE 2 END, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Idea{}
	for rows.Next() {
		var i Idea
		var tags string
		var created int64
		if err := rows.Scan(&i.ID, &i.Title, &i.Notes, &tags, &i.Status, &created); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(tags), &i.Tags)
		if i.Tags == nil {
			i.Tags = []string{}
		}
		i.CreatedAt = time.Unix(created, 0).UTC()
		out = append(out, i)
	}
	return out, rows.Err()
}

func (s *Store) AddIdea(ctx context.Context, i Idea) (Idea, error) {
	i.ID, i.CreatedAt = newID(), time.Now().UTC()
	if i.Tags == nil {
		i.Tags = []string{}
	}
	tags, _ := json.Marshal(i.Tags)
	_, err := s.db.ExecContext(ctx, `INSERT INTO ideas (id, title, notes, tags, status, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		i.ID, i.Title, i.Notes, string(tags), i.Status, i.CreatedAt.Unix())
	return i, err
}

func (s *Store) SetIdeaStatus(ctx context.Context, id, status string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE ideas SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// Delete efface une ligne de plans ou ideas (table choisie par le code, jamais par la requête).
func (s *Store) Delete(ctx context.Context, table, id string) (bool, error) {
	q := map[string]string{"plans": `DELETE FROM plans WHERE id = ?`, "ideas": `DELETE FROM ideas WHERE id = ?`}[table]
	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}
