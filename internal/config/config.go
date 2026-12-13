package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App         AppConfig
	DB          DBConfig
	JWT         JWTConfig
	OpenLibrary OpenLibraryConfig
	Crossref    CrossrefConfig
}

type OpenLibraryConfig struct {
	BaseURL   string
	UserAgent string
	Timeout   time.Duration
}

type CrossrefConfig struct {
	BaseURL   string
	Mailto    string
	UserAgent string
	Timeout   time.Duration
}

type AppConfig struct {
	Env  string
	Port string
}

type DBConfig struct {
	Host        string
	Port        string
	User        string
	Password    string
	Name        string
	AutoMigrate bool
}

type JWTConfig struct {
	Secret    string
	ExpiresIn time.Duration
}

func Load() (*Config, error) {
	// Load .env if present; ignore error if relying on system environment variables.
	_ = godotenv.Load()

	jwtHours := getEnvInt("JWT_EXPIRES_HOURS", 24)
	olTimeoutSec := getEnvInt("OPEN_LIBRARY_TIMEOUT_SECONDS", 10)
	crTimeoutSec := getEnvInt("CROSSREF_TIMEOUT_SECONDS", 10)
	cfg := &Config{
		App: AppConfig{
			Env:  getEnv("APP_ENV", "development"),
			Port: getEnv("APP_PORT", "8080"),
		},
		DB: DBConfig{
			Host:        getEnv("DB_HOST", "127.0.0.1"),
			Port:        getEnv("DB_PORT", "3306"),
			User:        getEnv("DB_USER", "root"),
			Password:    getEnv("DB_PASSWORD", ""),
			Name:        getEnv("DB_NAME", "perpustakaan_db"),
			AutoMigrate: getEnvBool("DB_AUTO_MIGRATE", true),
		},
		JWT: JWTConfig{
			Secret:    getEnv("JWT_SECRET", "dev-secret-change-me"),
			ExpiresIn: time.Duration(jwtHours) * time.Hour,
		},
		OpenLibrary: OpenLibraryConfig{
			BaseURL:   getEnv("OPEN_LIBRARY_BASE_URL", "https://openlibrary.org"),
			UserAgent: getEnv("OPEN_LIBRARY_USER_AGENT", "LibraryAPI/1.0 (library-api@local)"),
			Timeout:   time.Duration(olTimeoutSec) * time.Second,
		},
		Crossref: CrossrefConfig{
			BaseURL:   getEnv("CROSSREF_BASE_URL", "https://api.crossref.org"),
			Mailto:    getEnv("CROSSREF_MAILTO", "library-api@example.com"),
			UserAgent: getEnv("CROSSREF_USER_AGENT", "LibraryAPI/1.0 (mailto:library-api@example.com)"),
			Timeout:   time.Duration(crTimeoutSec) * time.Second,
		},
	}

	if cfg.App.Env == "production" && cfg.JWT.Secret == "dev-secret-change-me" {
		return nil, fmt.Errorf("JWT_SECRET must be set in production")
	}

	return cfg, nil
}

func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		d.User, d.Password, d.Host, d.Port, d.Name,
	)
}

func (d DBConfig) RootDSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		d.User, d.Password, d.Host, d.Port,
	)
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(val)
	if err != nil {
		return fallback
	}
	return parsed
}
