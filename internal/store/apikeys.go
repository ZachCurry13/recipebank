package store

import "time"

// APIKey says whether a person has a key for an outside assistant, never the key itself.
type APIKey struct {
	Has      bool   `json:"has"`
	Created  string `json:"created,omitempty"`
	LastUsed string `json:"last_used,omitempty"`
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
	var k struct {
		Created  string `db:"created_at"`
		LastUsed string `db:"last_used_at"`
	}
	if err := s.DB.Get(&k, `SELECT created_at, last_used_at FROM api_keys WHERE user_id = ?`, userID); err != nil {
		return APIKey{}, nil // none yet
	}
	return APIKey{Has: true, Created: k.Created, LastUsed: k.LastUsed}, nil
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
