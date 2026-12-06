package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	ThumbsDir  string
	HTTPAddr   string
	RenderWait time.Duration
}

func Load() Config {
	wait, err := time.ParseDuration(env("RENDER_WAIT", "1s"))
	if err != nil {
		wait = time.Second
	}
	return Config{
		DBHost:     env("DB_HOST", "localhost"),
		DBPort:     env("DB_PORT", "3306"),
		DBUser:     env("DB_USER", "root"),
		DBPassword: env("DB_PASSWORD", ""),
		DBName:     env("DB_NAME", "imgcrawler"),
		ThumbsDir:  env("THUMBS_DIR", "thumbnails"),
		HTTPAddr:   env("HTTP_ADDR", ":8080"),
		RenderWait: wait,
	}
}

func (c Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4", c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
