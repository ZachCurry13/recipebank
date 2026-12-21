package store

import (
	"database/sql"
	"errors"
	"time"
)

// APIKey says whether a person has a key for an outside assistant, never the key itself.
type APIKey struct {
	Has       bool
	Created   string `db:"created_at"`
	LastUsed  string `db:"last_used_at"`
	Connector int    `db:"connector"` // the version of the connector its assistant last fetched; 0 = not used as a connector
}

// SetAPIKey gives the user this key; an older key of theirs stops working.
func (s *Store) SetAPIKey(userID int64, token string) error {
	_, err := s.DB.Exec(`INSERT OR REPLACE INTO api_keys (user_id, token_hash, created_at) VALUES (?, ?, ?)`,
		userID, hashToken(token), time.Now().UTC().Format(time.RFC3339))
	return err
}

// UserByAPIKey finds the key's owner and notes the use; ErrNotFound for an unknown or revoked key.
func (s *Store) UserByAPIKey(token string) (*User, error) {
	h := hashToken(token)
	u, err := s.getUser(`SELECT `+userCols+` FROM users WHERE id = (SELECT user_id FROM api_keys WHERE token_hash = ?)`, h)
	if err == nil {
		_, _ = s.DB.Exec(`UPDATE api_keys SET last_used_at = ? WHERE token_hash = ?`, time.Now().UTC().Format(time.RFC3339), h)
	}
	return u, err
}

func (s *Store) APIKeyInfo(userID int64) (APIKey, error) {
	k := APIKey{Has: true}
	err := s.DB.Get(&k, `SELECT created_at, last_used_at, connector FROM api_keys WHERE user_id = ?`, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return APIKey{}, nil // none yet
	}
	return k, err
}

// ConnectorListed notes that the person's assistant fetched version v of the connector's tools.
func (s *Store) ConnectorListed(userID int64, v int) {
	_, _ = s.DB.Exec(`UPDATE api_keys SET connector = ? WHERE user_id = ?`, v, userID)
}

// ConnectorUsed is the version the person's assistant last fetched. One that uses the connector without having
// fetched it since versions are counted has an older copy (1).
func (s *Store) ConnectorUsed(userID int64) (v int) {
	_, _ = s.DB.Exec(`UPDATE api_keys SET connector = 1 WHERE user_id = ? AND connector = 0`, userID)
	_ = s.DB.Get(&v, `SELECT connector FROM api_keys WHERE user_id = ?`, userID)
	return
}

func (s *Store) RevokeAPIKey(userID int64) error {
	_, err := s.DB.Exec(`DELETE FROM api_keys WHERE user_id = ?`, userID)
	return err
}

// LatersOf counts the cards a person has waiting or ready in Read later.
func (s *Store) LatersOf(userID int64) (n int, err error) {
	err = s.DB.Get(&n, `SELECT COUNT(*) FROM later WHERE user_id = ?`, userID)
	return
}
