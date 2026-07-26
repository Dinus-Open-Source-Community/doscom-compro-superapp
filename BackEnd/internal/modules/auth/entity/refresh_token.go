package entity

import "time"

type RefreshToken struct {
	ID        int        `gorm:"primaryKey" json:"id"`
	UserId    int        `json:"user_id"`
	Token     string     `json:"token_hash"`
	Expires   *time.Time `json:"expires"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
