package bootstrap

import (
	"net/http"
	"web_doscom/internal/shared/config"
	"web_doscom/internal/shared/database"
	"web_doscom/internal/shared/logger"
	"web_doscom/internal/shared/storage"

	"github.com/gin-gonic/gin"
)

type App struct {
	cfg     *config.Config
	server  *http.Server
	db      *database.Database
	minio   *storage.MinioClient
	router  *gin.Engine
	modules Modules
	logger  *logger.Logger
}

func NewApp() (*App, error) {
	app := &App{}

	// initialize config
	app.InitConfig()

	// initialize logger
	if err := app.InitLogger(); err != nil {
		return nil, err
	}

	// initialize database
	if err := app.InitDatabase(); err != nil {
		return nil, err
	}

	// initialize minio
	if err := app.InitMinio(); err != nil {
		return nil, err
	}

	// initialize modules
	app.InitModules()

	// initialize router
	app.InitRoutes()

	// initialize server
	app.InitServer()

	return app, nil
}
