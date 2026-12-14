package models

import "time"

// APIToken authenticates a portal session. Only the SHA-256 hash of the token is stored, so a leaked
// database doesn't leak working tokens; the plain token is shown to the client once, at login.
type APIToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	TokenHash  string     `json:"-"`
	Name       string     `json:"name"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (APIToken) TableName() string { return "api_tokens" }

func (t APIToken) IsExpired(now time.Time) bool { return !now.Before(t.ExpiresAt) }
