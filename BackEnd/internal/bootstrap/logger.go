package bootstrap

import (
	"fmt"
	"web_doscom/internal/shared/logger"
)

func (a *App) InitLogger() error {
	log, err := logger.New(a.cfg.Log.Level)
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}

	a.logger = log
	return nil
}
