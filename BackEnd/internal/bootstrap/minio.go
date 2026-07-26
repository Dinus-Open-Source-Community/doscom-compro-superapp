package bootstrap

import (
	"fmt"
	"web_doscom/internal/shared/storage"
)

func (a *App) InitMinio() error {
	minio, err := storage.NewMinioClient(a.cfg.Minio)
	if err != nil {
		return fmt.Errorf("failed to initialize MinIO client: %w", err)
	}

	a.minio = minio
	return nil
}
