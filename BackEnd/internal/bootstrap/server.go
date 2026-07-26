package bootstrap

import (
	"fmt"
	"net/http"
	"time"

	"web_doscom/internal/shared/server"

	"github.com/gin-gonic/gin"
)

func (a *App) InitServer() {
	g := gin.Default()

	// CORS middleware
	g.Use(server.CORSMiddleware())
	a.server = &http.Server{
		Addr:         fmt.Sprintf("%s:%s", a.cfg.Server.Host, a.cfg.Server.Port),
		Handler:      g,
		IdleTimeout:  time.Minute,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
}
