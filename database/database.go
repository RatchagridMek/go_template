package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/RatchagridMek/go_template/config"
)

// PostgreSQL connection constants
const (
	connMaxLifetime = time.Hour
	connMaxIdleTime = time.Minute * 30
	maxIdleConns    = 10
	maxOpenConns    = 10
)

func NewPostgresDB(dbUrl string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dbUrl), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Panic("failed to connect to database", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Panic("failed to get generic database object", err)
	}

	sqlDB.SetMaxIdleConns(maxOpenConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime)

	return db
}

func PostgresUrl() string {
	cfg := config.C("")
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable&timezone=Asia/Bangkok",
		cfg.Database.PostgresUser,
		cfg.Database.PostgresPassword,
		cfg.Database.PostgresHost,
		cfg.Database.PostgresPort,
		cfg.Database.PostgresName)
}

// IsDatabaseReady checks if the provided Gorm database connection is healthy.
// It pings the underlying database connection to verify connectivity.
func IsDatabaseReady(db *gorm.DB) bool {
	if db == nil {
		log.Printf("Gorm DB connection is nil.")
		return false
	}

	// Get the underlying sql.DB instance from Gorm
	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("Error getting underlying sql.DB from Gorm: %v", err)
		return false
	}

	// Ping the database to check connectivity
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // Set a timeout for the ping
	defer cancel()

	err = sqlDB.PingContext(ctx)
	if err != nil {
		log.Printf("PostgreSQL database ping failed: %v", err)
		return false
	}

	log.Println("PostgreSQL database is ready.")
	return true
}
