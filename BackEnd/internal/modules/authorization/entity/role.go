package entity

import "time"

type Role struct {
	ID          int          `gorm:"primaryKey" json:"id"`
	Key         string       `gorm:"column:key;unique;not null" json:"key"`
	Description string       `json:"description"`
	Level       int          `gorm:"not null" json:"level"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

func (Role) TableName() string {
	return "roles"
}
