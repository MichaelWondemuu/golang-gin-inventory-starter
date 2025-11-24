package repository

import (
	"fmt"
	"log"
	"time"

	"github.com/michaelwondemuu/golang-gin-inventory-starter/internal/config"
	"github.com/michaelwondemuu/golang-gin-inventory-starter/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) error {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.DBHost, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBPort, cfg.DBSSL,
	)

	var err error
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err == nil {
			// Get underlying sql.DB to configure connection pool
			sqlDB, err := DB.DB()
			if err != nil {
				return fmt.Errorf("failed to get database instance: %w", err)
			}

			sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
			sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
			sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

			// Test connection
			if err := sqlDB.Ping(); err == nil {
				log.Println("connected to DB")

				// Run auto migrations
				if err := RunMigrations(); err != nil {
					return fmt.Errorf("failed to run migrations: %w", err)
				}

				return nil
			}
		}
		time.Sleep(200 * time.Millisecond)
	}

	return fmt.Errorf("could not connect to DB: %v", err)
}

func RunMigrations() error {
	// Auto migrate all models
	err := DB.AutoMigrate(
		&models.Item{},
		&models.Variant{},
		&models.Location{},
		&models.Inventory{},
		&models.InventoryAdjustment{},
	)
	if err != nil {
		return fmt.Errorf("failed to run auto migrations: %w", err)
	}

	log.Println("Migrations completed successfully")
	return nil
}