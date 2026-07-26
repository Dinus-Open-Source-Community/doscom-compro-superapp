package authorization

import (
	"web_doscom/internal/shared/database"
)

type Module struct {
	Service        *Service
	ResourcePolicy *ResourcePolicy
}

func NewModule(db *database.Database) *Module {
	service := NewService(db.GORM)

	return &Module{
		Service:        service,
		ResourcePolicy: NewResourcePolicy(service),
	}
}
