package db

import (
	"log"
	"quiz-app/backend/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(dsn string) {
	var err error
	DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}
	sqlDB.Exec("PRAGMA journal_mode=WAL;")
	sqlDB.Exec("PRAGMA foreign_keys=ON;")

	if err := DB.AutoMigrate(
		&models.DataSource{},
		&models.DataSourceFolder{},
		&models.Question{},
		&models.Choice{},
		&models.Folder{},
		&models.Quiz{},
		&models.QuizQuestion{},
		&models.AttemptQ{},
		&models.Attempt{},
		&models.Response{},
		&models.FlaggedQuestion{},
	); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
}
