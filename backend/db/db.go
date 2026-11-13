package db

import (
	"fmt"
	"quiz-app/backend/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is the shared connection used by handlers that haven't moved to the
// store layer yet. It goes away once every handler has.
var DB *gorm.DB

// Open connects to the SQLite database at dsn, enables WAL and foreign keys,
// and migrates the schema.
func Open(dsn string) (*gorm.DB, error) {
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.Exec("PRAGMA journal_mode=WAL;")
	sqlDB.Exec("PRAGMA foreign_keys=ON;")

	if err := gdb.AutoMigrate(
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
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return gdb, nil
}
