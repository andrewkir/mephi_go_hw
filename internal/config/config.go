package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server struct {
		Port string
	}
	DB struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
	}
	JWT struct {
		Secret string
	}
	Card struct {
		SecretKey string
	}
	CentralBank struct {
		BaseRate float64
	}
	Email struct {
		Host     string
		Port     int
		User     string
		Password string
	}
}

func Load() (*Config, error) {
	// Загружаем .env если файл существует (игнорируем ошибку — в prod переменные могут быть уже в окружении)
	_ = godotenv.Load()

	cfg := &Config{}

	cfg.Server.Port = getEnv("SERVER_PORT", "8080")

	cfg.DB.Host = getEnv("DB_HOST", "localhost")
	cfg.DB.Port = getEnv("DB_PORT", "5433")
	cfg.DB.User = getEnv("DB_USER", "banking_user")
	cfg.DB.Password = mustEnv("DB_PASSWORD")
	cfg.DB.Name = getEnv("DB_NAME", "banking_db")

	cfg.JWT.Secret = mustEnv("JWT_SECRET")

	cfg.Card.SecretKey = mustEnv("CARD_SECRET_KEY")

	baseRate, err := strconv.ParseFloat(getEnv("CENTRAL_BANK_BASE_RATE", "7.5"), 64)
	if err != nil {
		return nil, fmt.Errorf("неверный формат CENTRAL_BANK_BASE_RATE: %w", err)
	}
	cfg.CentralBank.BaseRate = baseRate

	cfg.Email.Host = getEnv("SMTP_HOST", "smtp.example.com")
	smtpPort, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	if err != nil {
		return nil, fmt.Errorf("неверный формат SMTP_PORT: %w", err)
	}
	cfg.Email.Port = smtpPort
	cfg.Email.User = getEnv("SMTP_USER", "")
	cfg.Email.Password = getEnv("SMTP_PASSWORD", "")

	return cfg, nil
}

// getEnv возвращает значение переменной окружения или defaultVal.
func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// mustEnv возвращает значение переменной окружения или паникует если она не задана.
func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("обязательная переменная окружения %s не задана", key))
	}
	return v
}
