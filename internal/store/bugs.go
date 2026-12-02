package store

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// SaveBug stores a report for days; only the token's hash is kept. Expired reports are removed.
func (s *Store) SaveBug(token, reporter, note, data string, days int) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.DB.Exec(`DELETE FROM bug_reports WHERE expires_at <= ?`, now); err != nil {
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO bug_reports (token_hash, reporter, note, data, expires_at) VALUES (?, ?, ?, ?, ?)`,
		hashToken(token), reporter, note, data, time.Now().UTC().AddDate(0, 0, days).Format(time.RFC3339))
	return err
}

// BugByToken returns a report's JSON; ErrNotFound when unknown or expired.
func (s *Store) BugByToken(token string) (string, error) {
	var data string
	err := s.DB.Get(&data, `SELECT data FROM bug_reports WHERE token_hash = ? AND expires_at > ?`,
		hashToken(token), time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return "", ErrNotFound
	}
	return data, nil
}

// DeleteBug removes a report (stops its link).
func (s *Store) DeleteBug(token string) error {
	_, err := s.DB.Exec(`DELETE FROM bug_reports WHERE token_hash = ?`, hashToken(token))
	return err
}

// NewBugAccess makes the one link that lists every report (replacing the old one), good for days.
func (s *Store) NewBugAccess(token string, days int) error {
	if _, err := s.DB.Exec(`DELETE FROM bug_access`); err != nil {
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO bug_access (token_hash, expires_at) VALUES (?, ?)`,
		hashToken(token), time.Now().UTC().AddDate(0, 0, days).Format(time.RFC3339))
	return err
}

// StopBugAccess ends the list link.
func (s *Store) StopBugAccess() error {
	_, err := s.DB.Exec(`DELETE FROM bug_access`)
	return err
}

// BugAccessOK reports whether the list link is known and not over.
func (s *Store) BugAccessOK(token string) bool {
	var n int
	s.DB.Get(&n, `SELECT COUNT(*) FROM bug_access WHERE token_hash = ? AND expires_at > ?`,
		hashToken(token), time.Now().UTC().Format(time.RFC3339))
	return n > 0
}

// BugSummary is one report in the list.
type BugSummary struct {
	ID        string `db:"id" json:"id"`
	Reporter  string `db:"reporter" json:"reporter"`
	Note      string `db:"note" json:"note"`
	CreatedAt string `db:"created_at" json:"created_at"`
	ExpiresAt string `db:"expires_at" json:"expires_at"`
}

// ListBugs returns the reports that haven't expired, newest first.
func (s *Store) ListBugs() ([]BugSummary, error) {
	out := []BugSummary{}
	err := s.DB.Select(&out, `SELECT substr(token_hash, 1, 12) AS id, reporter, note, created_at, expires_at
		FROM bug_reports WHERE expires_at > ? ORDER BY created_at DESC`, time.Now().UTC().Format(time.RFC3339))
	return out, err
}

// BugByID returns one report's JSON by the id ListBugs gave.
func (s *Store) BugByID(id string) (string, error) {
	var data string
	if len(id) != 12 {
		return "", ErrNotFound
	}
	err := s.DB.Get(&data, `SELECT data FROM bug_reports WHERE substr(token_hash, 1, 12) = ? AND expires_at > ?`,
		id, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return "", ErrNotFound
	}
	return data, nil
}

// DeleteBugByID removes a report by the id ListBugs gave.
func (s *Store) DeleteBugByID(id string) error {
	if len(id) != 12 {
		return ErrNotFound
	}
	_, err := s.DB.Exec(`DELETE FROM bug_reports WHERE substr(token_hash, 1, 12) = ?`, id)
	return err
}
