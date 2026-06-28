package database

import (
	"url-shortner/internal/config"
	"url-shortner/internal/models"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func New(cfg *config.Config, log *zap.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DB.DSN()), &gorm.Config{
		// Translate driver-specific errors (e.g. unique violations) into
		// portable gorm errors like gorm.ErrDuplicatedKey.
		TranslateError: true,
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&models.User{}, &models.URL{}); err != nil {
		return nil, err
	}

	log.Info("database connected and migrated")
	return db, nil
}
