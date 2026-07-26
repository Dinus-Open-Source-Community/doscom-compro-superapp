package bootstrap

import "web_doscom/internal/shared/config"

func (a *App) InitConfig() {
	a.cfg = config.Load()
}
