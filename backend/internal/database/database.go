package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/config"
	"github.com/example/subscription-monitor/internal/models"
)

// Connect создаёт подключение к PostgreSQL через GORM.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	log.Println("database connected")
	return db, nil
}

// AutoMigrate выполняет автоматические миграции для моделей.
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Subscription{},
		&models.PasswordResetCode{},
		&models.EmailAccount{},
	)
}

