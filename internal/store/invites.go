package store

import "time"

// Invite is a one-time link for a person in Family to make their own sign-in.
type Invite struct {
	PersonID int64  `db:"person_id" json:"person_id"`
	Role     string `db:"role" json:"role"`
}

// NewInvite stores an invite good for days; an older invite for the same person stops working.
func (s *Store) NewInvite(token string, personID int64, role string, days int) error {
	now := time.Now().UTC()
	if _, err := s.DB.Exec(`DELETE FROM invites WHERE person_id = ? OR expires_at <= ?`, personID, now.Format(time.RFC3339)); err != nil {
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO invites (token_hash, person_id, role, expires_at) VALUES (?, ?, ?, ?)`,
		hashToken(token), personID, role, now.AddDate(0, 0, days).Format(time.RFC3339))
	return err
}

// InviteByToken returns a live invite; ErrNotFound when unknown, used or expired.
func (s *Store) InviteByToken(token string) (Invite, error) {
	var in Invite
	err := s.DB.Get(&in, `SELECT person_id, role FROM invites WHERE token_hash = ? AND expires_at > ?`,
		hashToken(token), time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return in, ErrNotFound
	}
	return in, nil
}

// UseInvite ends an invite once its account exists.
func (s *Store) UseInvite(token string) error {
	_, err := s.DB.Exec(`DELETE FROM invites WHERE token_hash = ?`, hashToken(token))
	return err
}
