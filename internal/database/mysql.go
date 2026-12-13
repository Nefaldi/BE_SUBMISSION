package database

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"library-api/internal/config"
	"library-api/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var validDBName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func NewMySQL(cfg config.DBConfig, env string) (*gorm.DB, error) {
	logLevel := logger.Warn
	if env == "development" {
		logLevel = logger.Info
	}

	gormCfg := &gorm.Config{
		Logger:         logger.Default.LogMode(logLevel),
		TranslateError: true,
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN()), gormCfg)
	if err != nil && cfg.AutoMigrate && isUnknownDatabaseError(err) {
		if createErr := ensureDatabase(cfg); createErr != nil {
			return nil, createErr
		}
		db, err = gorm.Open(mysql.Open(cfg.DSN()), gormCfg)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping MySQL: %w", err)
	}

	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Author{},
		&model.Category{},
		&model.Book{},
		&model.Borrowing{},
	)
}

func isUnknownDatabaseError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "Error 1049") || strings.Contains(msg, "Unknown database")
}

func ensureDatabase(cfg config.DBConfig) error {
	if !validDBName.MatchString(cfg.Name) {
		return fmt.Errorf("invalid database name: %q", cfg.Name)
	}

	bootstrapDB, err := gorm.Open(mysql.Open(cfg.RootDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL server: %w", err)
	}

	sqlDB, err := bootstrapDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get bootstrap sql.DB: %w", err)
	}
	defer sqlDB.Close()

	query := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		cfg.Name,
	)
	if err := bootstrapDB.Exec(query).Error; err != nil {
		return fmt.Errorf("failed to create database %q: %w", cfg.Name, err)
	}

	return nil
}
