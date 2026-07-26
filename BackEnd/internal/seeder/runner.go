package seeder

import (
	"log"
	"web_doscom/internal/config"

	"gorm.io/gorm"
)

type SeederFunc func(tx *gorm.DB)

type Seeder struct {
	Name string
	Fn   SeederFunc
}

func RunAllSeeders(db *gorm.DB, minioClient *config.MinioClient) {
	log.Println("Starting database seeding...")

	seeders := []Seeder{
		{"rbac", SeedRBAC},
		{"users", SeedUsers},
		{"pengurus", func(tx *gorm.DB) {
			RunSeedPengurus(tx, minioClient)
		}},
		{"work", func(tx *gorm.DB) {
			RunSeedWorks(tx, minioClient)
		}},
		{"blog", func(tx *gorm.DB) {
			RunSeedBlogs(tx)
		}},
		{"history", func(tx *gorm.DB) {
			RunSeedHistory(tx, minioClient)
		}},
	}

	for _, s := range seeders {
		runSeeder(db, s.Name, s.Fn)
	}

	log.Println("Database seeding completed.")
}

func runSeeder(db *gorm.DB, name string, fn SeederFunc) {
	log.Printf("Seeding %s...", name)

	tx := db.Begin()
	if tx.Error != nil {
		log.Fatalf("failed to start transaction: %v", tx.Error)
	}

	fn(tx)

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		log.Fatalf("seeder %s failed: %v", name, err)
	}

	log.Printf("Seeding %s done", name)
}
