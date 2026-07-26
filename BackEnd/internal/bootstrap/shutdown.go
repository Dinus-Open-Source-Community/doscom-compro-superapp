package bootstrap

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func (a *App) Run() error {
	go func() {
		a.logger.Info("Starting server", zap.String("Addr", a.server.Addr))
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.logger.Error("Failed to start server", zap.Error(err))
			os.Exit(1)
		}
	}()

	// wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	a.logger.Info("Shutting down server")

	// deadline to wait for
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		a.logger.Error("Failed to gracefully shutdown the server", zap.Error(err))
		return err
	}

	if err := a.db.Close(); err != nil {
		a.logger.Error("Failed to close database connection", zap.Error(err))
		return err
	}

	a.logger.Info("Server shutdown gracefully, :)")
	return nil
}
