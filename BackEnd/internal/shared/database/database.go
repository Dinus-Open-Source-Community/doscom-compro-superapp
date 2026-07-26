package database

import (
	"fmt"
	"web_doscom/internal/shared/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	GORM *gorm.DB
}

func New(cfg config.DatabaseConfig) (*Database, error) {

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable&search_path=public", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DatabaseName)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database with GORM: %w", err)
	}

	return &Database{
		GORM: db,
	}, nil
}

func (d *Database) Close() error {
	sqlDB, err := d.GORM.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("failed to close GORM connection: %w", err)
	}

	return nil
}
