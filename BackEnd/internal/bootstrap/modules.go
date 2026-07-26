package bootstrap

import (
	"web_doscom/internal/modules/auth"
	"web_doscom/internal/modules/blog"
	"web_doscom/internal/modules/gallery"
	"web_doscom/internal/modules/history"
	"web_doscom/internal/modules/upload"
	"web_doscom/internal/modules/user"
	"web_doscom/internal/modules/work"
)

type Modules struct {
	Auth    *auth.Module
	Blog    *blog.Module
	Gallery *gallery.Module
	History *history.Module
	Upload  *upload.Module
	User    *user.Module
	Work    *work.Module
}

func (a *App) InitModules() {

}
