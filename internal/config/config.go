package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTP     HTTPConfig
	Database DatabaseConfig
	Auth     AuthConfig
	Storage  StorageConfig
	Cache    CacheConfig
}

type HTTPConfig struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	ConnectTimeout  time.Duration
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

type AuthConfig struct {
	AdminToken string
	SessionTTL time.Duration
}

type StorageConfig struct {
	Path        string
	MaxFileSize int64
	MaxJSONSize int64
}

type CacheConfig struct {
	TTL              time.Duration
	ListCapacity     int
	MetadataCapacity int
	ContentCapacity  int
	MaxContentSize   int64
}

func Load() (Config, error) {
	cfg := Config{
		HTTP: HTTPConfig{
			Addr: getEnv("HTTP_ADDR", ":8080"),
		},
		Database: DatabaseConfig{
			URL: os.Getenv("DATABASE_URL"),
		},
		Auth: AuthConfig{
			AdminToken: os.Getenv("AUTH_ADMIN_TOKEN"),
		},
		Storage: StorageConfig{
			Path: getEnv("STORAGE_PATH", "./data/documents"),
		},
	}

	if cfg.Database.URL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.Auth.AdminToken == "" {
		return Config{}, fmt.Errorf("ADMIN_TOKEN is required")
	}

	durations := []struct {
		key      string
		fallback time.Duration
		target   *time.Duration
	}{
		{"HTTP_READ_TIMEOUT", 30 * time.Second, &cfg.HTTP.ReadTimeout},
		{"HTTP_WRITE_TIMEOUT", 60 * time.Second, &cfg.HTTP.WriteTimeout},
		{"HTTP_IDLE_TIMEOUT", 120 * time.Second, &cfg.HTTP.IdleTimeout},
		{"HTTP_SHUTDOWN_TIMEOUT", 10 * time.Second, &cfg.HTTP.ShutdownTimeout},
		{"SESSION_TTL", 24 * time.Hour, &cfg.Auth.SessionTTL},
		{"CACHE_TTL", 5 * time.Minute, &cfg.Cache.TTL},
		{"DB_CONNECT_TIMEOUT", 5 * time.Second, &cfg.Database.ConnectTimeout},
		{"DB_MAX_CONN_LIFETIME", time.Hour, &cfg.Database.MaxConnLifetime},
		{"DB_MAX_CONN_IDLE_TIMEOUT", 15 * time.Minute, &cfg.Database.MaxConnIdleTime},
	}

	for _, item := range durations {
		value, err := getDuration(item.key, item.fallback)
		if err != nil {
			return Config{}, err
		}
		*item.target = value
	}

	sizes := []struct {
		key      string
		fallback int64
		target   *int64
	}{
		{"MAX_FILE_SIZE", 32 << 20, &cfg.Storage.MaxFileSize},
		{"MAX_JSON_SIZE", 1 << 20, &cfg.Storage.MaxJSONSize},
		{"CACHE_MAX_CONTENT_SIZE", 1 << 20, &cfg.Cache.MaxContentSize},
	}

	for _, item := range sizes {
		value, err := getInt64(item.key, item.fallback)
		if err != nil {
			return Config{}, err
		}
		*item.target = value
	}

	capacities := []struct {
		key      string
		fallback int
		target   *int
	}{
		{"CACHE_LIST_CAPACITY", 512, &cfg.Cache.ListCapacity},
		{"CACHE_METADATA_CAPACITY", 4096, &cfg.Cache.MetadataCapacity},
		{"CACHE_CONTENT_CAPACITY", 128, &cfg.Cache.ContentCapacity},
	}

	for _, item := range capacities {
		value, err := getInt(item.key, item.fallback)
		if err != nil {
			return Config{}, err
		}
		*item.target = value
	}

	maxConns, err := getInt64("DB_MAX_CONNS", 20)
	if err != nil {
		return Config{}, err
	}

	minConns, err := getInt64("DB_MIN_CONNS", 2)
	if err != nil {
		return Config{}, err
	}

	if maxConns > 1<<31-1 || minConns > maxConns {
		return Config{}, fmt.Errorf("invalid database pool limits")
	}

	cfg.Database.MaxConns = int32(maxConns)
	cfg.Database.MinConns = int32(minConns)

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}
	return value
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", key)
	}
	return duration, nil
}

func getInt64(key string, fallback int64) (int64, error) {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback, nil
	}

	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil || number <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	return number, nil
}

func getInt(key string, fallback int) (int, error) {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback, nil
	}
	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	return number, nil
}
