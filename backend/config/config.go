package config

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	Port       string
	UploadDir  string
}

func Load() *Config {
	// load .env file (safe kahit wala)
	_ = godotenv.Load()

	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "one_photo_a_day"),
		JWTSecret:  getEnv("JWT_SECRET", "supersecretkey_change_in_production"),
		Port:       getEnv("PORT", "8080"),
		UploadDir:  resolveUploadDir(getEnv("UPLOAD_DIR", "./uploads")),
	}
}

func (c *Config) ProcessedDir() string {
	return filepath.Join(c.UploadDir, "processed")
}

func resolveUploadDir(dir string) string {
	if filepath.IsAbs(dir) {
		return dir
	}
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}