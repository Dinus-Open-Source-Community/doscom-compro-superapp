package entity

import "time"

type Permission struct {
	ID          int       `gorm:"primaryKey" json:"id"`
	Key         string    `gorm:"column:key;unique;not null" json:"key"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Permission) TableName() string {
	return "permissions"
}
