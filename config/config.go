package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"e-commerce-api/internal/model"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

type AppConfig struct {
	AppPort        string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	JWTSecret      string
	JWTExpireHours int
}

func Setup() *AppConfig {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	cfg := &AppConfig{
		AppPort:        getEnv("PORT", "8080"),
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnv("DB_PORT", "5432"),
		DBUser:         getEnv("DB_USER", "ecommerce_user"),
		DBPassword:     getEnv("DB_PASSWORD", "ecommerce_password"),
		DBName:         getEnv("DB_NAME", "ecommerce_db"),
		JWTSecret:      getEnv("JWT_SIGNING_KEY", "supersecretkey"),
		JWTExpireHours: getEnvAsInt("JWT_EXPIRE_HOURS", 24),
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Europe/Istanbul",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = DB.AutoMigrate(
		&model.User{},
		&model.Product{},
		&model.Order{},
		&model.Cart{},
		&model.Category{},
	)
	if err != nil {
		log.Fatal("Database migration failed:", err)
	}

	return cfg
}

func getEnv(key string, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	if valueStr, exists := os.LookupEnv(key); exists {
		if value, err := strconv.Atoi(valueStr); err == nil {
			return value
		}
	}
	return defaultVal
}
