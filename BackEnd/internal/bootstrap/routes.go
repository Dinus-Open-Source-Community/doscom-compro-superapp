package bootstrap

import (
	"net/http"

	"web_doscom/internal/shared/server"

	"github.com/gin-gonic/gin"
)

func (a *App) InitRoutes() {
	r := gin.Default()

	// CORS middleware
	r.Use(server.CORSMiddleware())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API routes
	//v1 := r.Group("/api/v1")

	a.router = r
}

// func Routes(g *gin.Engine, app *config.Application) http.Handler {
//
// 	v1 := g.Group("api/v1")
// 	{
// 		// auth
// 		authService := auth.NewAuthService(&app.Model.Users, &app.Model.RefreshToken)
// 		authHandler := auth.NewUserauth(authService)
//
// 		// user
// 		userService := service.NewUserService(&app.Model.Users)
// 		userHandler := handler.NewUserHandler(userService)
//
// 		// Initialize storage service if MinIO is available
// 		var storageService *service.StorageService
// 		if app.MinioClient != nil {
// 			// storageService = service.NewStorageService(app.MinioClient, app.DB)
// 			storageService = service.NewStorageService(
// 				app.MinioClient,
// 				&app.Model.FileUploads,
// 			)
// 		}
// 		// storageHandler := handler.NewStorageHandler(storageService)
// 		// Register upload routes if MinIO is available
// 		if storageService != nil {
// 			storageHandler := handler.NewStorageHandler(storageService)
// 			routes.RegisterUploadRoutes(v1, storageHandler)
// 		}
//
// 		galleryService := service.NewGalleryService(&app.Model.Gallery, storageService)
// 		galleryHandler := handler.NewUploadHandler(galleryService, storageService)
//
// 		// work
// 		workService := service.NewWorkService(
// 			&app.Model.Works,
// 			galleryService,
// 			&app.Model.Pengurus,
// 			&app.Model.WorkGallery,
// 		)
// 		workHandler := handler.NewWorkHandler(workService)
// 		// pengurus
// 		pengurusService := service.NewPengurusService(
// 			&app.Model.Pengurus,
// 			&app.Model.PengurusSosmed,
// 			galleryService,
// 			app.DB,
// 		)
// 		pengurusHandler := handler.NewPengurusHandler(pengurusService, storageService)
//
// 		blogService := service.NewBlogService(
// 			app.DB,
// 			&app.Model.Blogs,
// 			&app.Model.BlogGallery,
// 			galleryService,
// 		)
// 		blogHandler := handler.NewBlogHandler(blogService)
//
// 		historyService := service.NewHistoryService(
// 			&app.Model.HistoryTimeline,
// 			&app.Model.HistoryPhotos,
// 		)
// 		historyHandler := handler.NewHistoryHandler(historyService)
//
// 		routes.AuthRoutes(v1, authHandler)
// 		routes.UserControllerRoute(v1, userHandler)
// 		routes.RegisterWorkRoutes(v1, workHandler)
// 		routes.GalleryRoute(v1, galleryHandler)
// 		routes.RegisterPengurusRoutes(v1, pengurusHandler)
// 		routes.RegisterBlogRoutes(v1, blogHandler)
// 		routes.RegisterHistoryRoutes(v1, historyHandler)
//
// 		// swagger
// 		g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
// 	}
//
// 	return g
// }
