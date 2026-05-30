package models

import "time"

type User struct {
	PublicID string `json:"public_id"`

	PublicKey string `json:"public_key"`

	PublicSalt string `json:"public_salt"`

	AuthVerifier string `json:"-"`

	LastStateHash string `json:"last_state_hash"`

	LastSequenceID uint64 `json:"last_sequence_id"`

	SupportHash string `json:"-"`

	IsLocked bool `json:"is_locked"`

	CreatedAt time.Time `json:"created_at"`
}
