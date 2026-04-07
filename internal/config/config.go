package config

import (
    "fmt"
    "os"

    "github.com/joho/godotenv"
)

type Config struct {
    AppName  string
    Port     string
    DBUser   string
    DBPass   string
    DBHost   string
    DBPort   string
    DBName   string
    JWTSecret string
}

func Load() *Config {
    // Load .env file
    if err := godotenv.Load(); err != nil {
        // Ignore error if .env not found, use env vars
    }

    return &Config{
        AppName:  getEnv("APP_NAME", "ecommerce-api"),
        Port:     getEnv("PORT", "8080"),
        DBUser:   getEnv("DB_USER", "root"),
        DBPass:   getEnv("DB_PASS", "password"),
        DBHost:   getEnv("DB_HOST", "127.0.0.1"),
        DBPort:   getEnv("DB_PORT", "3306"),
        DBName:   getEnv("DB_NAME", "ecommerce"),
        JWTSecret:getEnv("JWT_SECRET", "secret"),
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}

func (c *Config) DSN() string {
    return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName)
}
