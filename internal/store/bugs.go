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
