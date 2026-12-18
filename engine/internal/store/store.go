// Package store keeps attempts, questions and grades in SQLite so progress
// survives restarts and can be analysed per domain.
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/riweston/kube-drills/engine/internal/check"
)

type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS attempts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  kind TEXT NOT NULL,          -- lab | lesson | exam
  ref TEXT NOT NULL,           -- task id or exam id
  title TEXT NOT NULL,
  status TEXT NOT NULL,        -- preparing | active | ended | failed
  pass_mark INTEGER NOT NULL DEFAULT 0,
  duration_s INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  started_at INTEGER,          -- clock start (after setup)
  ended_at INTEGER
);
CREATE TABLE IF NOT EXISTS questions (
  attempt_id INTEGER NOT NULL,
  idx INTEGER NOT NULL,
  task_id TEXT NOT NULL,
  domain TEXT NOT NULL,
  weight INTEGER NOT NULL,
  vars TEXT NOT NULL DEFAULT '{}',
  flagged INTEGER NOT NULL DEFAULT 0,
  notes TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (attempt_id, idx)
);
CREATE TABLE IF NOT EXISTS grades (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  attempt_id INTEGER NOT NULL,
  idx INTEGER NOT NULL,
  at INTEGER NOT NULL,
  passed INTEGER NOT NULL,
  total INTEGER NOT NULL,
  results TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS grades_q ON grades(attempt_id, idx, id);
`

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	// added later: databases from older builds get the column on open.
	// assisted = the step was done for you (lessons), so it doesn't count as solved.
	if _, err := db.Exec(`ALTER TABLE questions ADD COLUMN assisted INTEGER NOT NULL DEFAULT 0`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column") {
		return nil, err
	}
	return &Store{db: db}, nil
}

type Attempt struct {
	ID        int64      `json:"id"`
	Kind      string     `json:"kind"`
	Ref       string     `json:"ref"`
	Title     string     `json:"title"`
	Status    string     `json:"status"`
	PassMark  int        `json:"pass_mark"`
	Duration  int64      `json:"duration_s"`
	CreatedAt time.Time  `json:"created_at"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
}

type Question struct {
	AttemptID int64             `json:"attempt_id"`
	Idx       int               `json:"idx"`
	TaskID    string            `json:"task_id"`
	Domain    string            `json:"domain"`
	Weight    int               `json:"weight"`
	Vars      map[string]string `json:"-"`
	Flagged   bool              `json:"flagged"`
	Assisted  bool              `json:"assisted"`
	Notes     string            `json:"notes"`
	Grade     *Grade            `json:"grade,omitempty"`
}

type Grade struct {
	At      time.Time      `json:"at"`
	Passed  int            `json:"passed"`
	Total   int            `json:"total"`
	Results []check.Result `json:"results"`
}

func (g *Grade) Fraction() float64 {
	if g == nil || g.Total == 0 {
		return 0
	}
	return float64(g.Passed) / float64(g.Total)
}

func (s *Store) CreateAttempt(a *Attempt, qs []Question) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// one live attempt at a time
	if _, err := tx.Exec(`UPDATE attempts SET status='ended', ended_at=? WHERE status IN ('preparing','active')`, time.Now().Unix()); err != nil {
		return err
	}
	a.CreatedAt = time.Now()
	res, err := tx.Exec(`INSERT INTO attempts(kind,ref,title,status,pass_mark,duration_s,created_at) VALUES(?,?,?,?,?,?,?)`,
		a.Kind, a.Ref, a.Title, a.Status, a.PassMark, a.Duration, a.CreatedAt.Unix())
	if err != nil {
		return err
	}
	a.ID, _ = res.LastInsertId()
	for _, q := range qs {
		vars, _ := json.Marshal(q.Vars)
		if _, err := tx.Exec(`INSERT INTO questions(attempt_id,idx,task_id,domain,weight,vars) VALUES(?,?,?,?,?,?)`,
			a.ID, q.Idx, q.TaskID, q.Domain, q.Weight, string(vars)); err != nil {
			return err
		}
		if a.Kind == "lab" || a.Kind == "lesson" { // a lab's notepad carries over from the last time you did it
			if _, err := tx.Exec(`UPDATE questions SET notes=COALESCE((
  SELECT q.notes FROM questions q JOIN attempts a ON a.id=q.attempt_id
  WHERE a.kind IN ('lab','lesson') AND q.task_id=? AND q.attempt_id<? ORDER BY q.attempt_id DESC LIMIT 1), '')
WHERE attempt_id=? AND idx=?`, q.TaskID, a.ID, a.ID, q.Idx); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) SetStatus(id int64, status string) error {
	var err error
	switch status {
	case "active":
		_, err = s.db.Exec(`UPDATE attempts SET status=?, started_at=? WHERE id=?`, status, time.Now().Unix(), id)
	case "ended", "failed":
		_, err = s.db.Exec(`UPDATE attempts SET status=?, ended_at=? WHERE id=? AND status!='ended'`, status, time.Now().Unix(), id)
	default:
		_, err = s.db.Exec(`UPDATE attempts SET status=? WHERE id=?`, status, id)
	}
	return err
}

func scanAttempt(row interface{ Scan(...any) error }) (*Attempt, error) {
	var a Attempt
	var created int64
	var started, ended sql.NullInt64
	if err := row.Scan(&a.ID, &a.Kind, &a.Ref, &a.Title, &a.Status, &a.PassMark, &a.Duration, &created, &started, &ended); err != nil {
		return nil, err
	}
	a.CreatedAt = time.Unix(created, 0)
	if started.Valid {
		t := time.Unix(started.Int64, 0)
		a.StartedAt = &t
	}
	if ended.Valid {
		t := time.Unix(ended.Int64, 0)
		a.EndedAt = &t
	}
	return &a, nil
}

const attemptCols = `id,kind,ref,title,status,pass_mark,duration_s,created_at,started_at,ended_at`

func (s *Store) Attempt(id int64) (*Attempt, error) {
	return scanAttempt(s.db.QueryRow(`SELECT `+attemptCols+` FROM attempts WHERE id=?`, id))
}

// Current returns the live attempt, or nil.
func (s *Store) Current() (*Attempt, error) {
	a, err := scanAttempt(s.db.QueryRow(`SELECT ` + attemptCols + ` FROM attempts WHERE status IN ('preparing','active') ORDER BY id DESC LIMIT 1`))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

func (s *Store) Attempts(limit int) ([]*Attempt, error) {
	rows, err := s.db.Query(`SELECT `+attemptCols+` FROM attempts ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Attempt
	for rows.Next() {
		a, err := scanAttempt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Questions(attemptID int64) ([]*Question, error) {
	rows, err := s.db.Query(`SELECT idx,task_id,domain,weight,vars,flagged,assisted,notes FROM questions WHERE attempt_id=? ORDER BY idx`, attemptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Question
	for rows.Next() {
		q := &Question{AttemptID: attemptID}
		var vars string
		var flagged, assisted int
		if err := rows.Scan(&q.Idx, &q.TaskID, &q.Domain, &q.Weight, &vars, &flagged, &assisted, &q.Notes); err != nil {
			return nil, err
		}
		q.Flagged, q.Assisted = flagged == 1, assisted == 1
		_ = json.Unmarshal([]byte(vars), &q.Vars)
		out = append(out, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, q := range out {
		q.Grade, _ = s.LastGrade(attemptID, q.Idx)
	}
	return out, nil
}

func (s *Store) SetAssisted(attemptID int64, idx int) error {
	_, err := s.db.Exec(`UPDATE questions SET assisted=1 WHERE attempt_id=? AND idx=?`, attemptID, idx)
	return err
}

func (s *Store) SetFlag(attemptID int64, idx int, flagged bool) error {
	v := 0
	if flagged {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE questions SET flagged=? WHERE attempt_id=? AND idx=?`, v, attemptID, idx)
	return err
}

func (s *Store) SetNotes(attemptID int64, idx int, notes string) error {
	_, err := s.db.Exec(`UPDATE questions SET notes=? WHERE attempt_id=? AND idx=?`, notes, attemptID, idx)
	return err
}

func (s *Store) SaveGrade(attemptID int64, idx int, g *Grade) error {
	b, _ := json.Marshal(g.Results)
	_, err := s.db.Exec(`INSERT INTO grades(attempt_id,idx,at,passed,total,results) VALUES(?,?,?,?,?,?)`,
		attemptID, idx, g.At.Unix(), g.Passed, g.Total, string(b))
	return err
}

func (s *Store) LastGrade(attemptID int64, idx int) (*Grade, error) {
	var g Grade
	var at int64
	var results string
	err := s.db.QueryRow(`SELECT at,passed,total,results FROM grades WHERE attempt_id=? AND idx=? ORDER BY id DESC LIMIT 1`, attemptID, idx).
		Scan(&at, &g.Passed, &g.Total, &results)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	g.At = time.Unix(at, 0)
	_ = json.Unmarshal([]byte(results), &g.Results)
	return &g, nil
}

// DomainStat is the average last-grade score per domain across all attempts.
type DomainStat struct {
	Domain    string  `json:"domain"`
	Questions int     `json:"questions"`
	Score     float64 `json:"score"` // 0..1
}

func (s *Store) DomainStats() ([]DomainStat, error) {
	rows, err := s.db.Query(`
SELECT q.domain, COUNT(*), AVG(CAST(g.passed AS REAL)/g.total)
FROM questions q
JOIN grades g ON g.id = (SELECT id FROM grades WHERE attempt_id=q.attempt_id AND idx=q.idx ORDER BY id DESC LIMIT 1)
WHERE g.total > 0 AND q.assisted = 0
GROUP BY q.domain`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DomainStat
	for rows.Next() {
		var d DomainStat
		if err := rows.Scan(&d.Domain, &d.Questions, &d.Score); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// TaskStat is how a task went across every attempt that graded it.
type TaskStat struct {
	TaskID string  `json:"task_id"`
	Tries  int     `json:"tries"` // graded questions
	Best   float64 `json:"best"`  // 0..1
	Last   float64 `json:"last"`  // 0..1, most recent grade
}

func (s *Store) TaskStats() (map[string]*TaskStat, error) {
	rows, err := s.db.Query(`
SELECT q.task_id, CAST(g.passed AS REAL)/g.total
FROM questions q
JOIN grades g ON g.id = (SELECT id FROM grades WHERE attempt_id=q.attempt_id AND idx=q.idx ORDER BY id DESC LIMIT 1)
WHERE g.total > 0 AND q.assisted = 0
ORDER BY g.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]*TaskStat{}
	for rows.Next() {
		var id string
		var r float64
		if err := rows.Scan(&id, &r); err != nil {
			return nil, err
		}
		t := out[id]
		if t == nil {
			t = &TaskStat{TaskID: id}
			out[id] = t
		}
		t.Tries++
		t.Last = r
		if r > t.Best {
			t.Best = r
		}
	}
	return out, rows.Err()
}
