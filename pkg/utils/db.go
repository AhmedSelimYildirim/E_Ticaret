package utils

import (
	"fmt"
	"log"

	"e-commerce-api/config"         // Kendi config path'inizi kullanın
	"e-commerce-api/internal/model" // Kendi model path'inizi kullanın

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB(cfg *config.AppConfig) {
	// PostgreSQL Bağlantı String'i (DSN) oluşturma
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Europe/Istanbul",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Veritabanına bağlanılamadı (%s:%s): %v", cfg.DBHost, cfg.DBPort, err)
	}

	log.Println("✅ Veritabanı bağlantısı başarılı.")

	// Otomatik Migrasyon (E-Ticaret Modellerine göre güncellendi)
	err = DB.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Product{},
		&model.Order{},
		&model.Cart{}, // Hem Sepet hem Sipariş Kalemi
	)

	if err != nil {
		log.Fatal("❌ Veritabanı migrasyonu başarısız: ", err)
	}

	log.Println("✅ Veritabanı migrasyonu başarılı.")
}
