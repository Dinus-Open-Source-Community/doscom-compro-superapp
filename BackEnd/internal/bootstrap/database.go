package bootstrap

import (
	"fmt"
	"web_doscom/internal/shared/database"
)

func (a *App) InitDatabase() error {
	db, err := database.New(a.cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	a.db = db
	return nil
}
