package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB instance
var DB *gorm.DB

// Connect initializes the database connection
func Connect(path string) error {
	var err error
	DB, err = gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		return err
	}

	if err := configureSQLite(); err != nil {
		return err
	}

	return autoMigrate()
}

// autoMigrate runs database migrations
func autoMigrate() error {
	log.Println("Running database migrations...")
	return DB.AutoMigrate(
		&Activity{},
		&BlockedSite{},
		&PomodoroSession{},
		&Setting{},
		&DailyStats{},
		&BypassLog{},
	)
}

func configureSQLite() error {
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	}

	for _, pragma := range pragmas {
		if err := DB.Exec(pragma).Error; err != nil {
			return err
		}
	}
	log.Println("SQLite pragmas configured (WAL, NORMAL sync, busy_timeout, foreign_keys)")
	return nil
}
