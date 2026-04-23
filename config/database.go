package config

import (
	"fmt"
	"log"
	"os"

	"golang-api-project/models"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDatabase initializes database connection
func InitDatabase() {
	var err error
	dbDriver := os.Getenv("DB_DRIVER")

	if dbDriver == "mysql" {
		DB, err = initMySQLDatabase()
	} else if dbDriver == "postgres" {
		DB, err = initPostgresDatabase()
	} else {
		log.Fatal("Unsupported database driver. Use 'mysql' or 'postgres'")
	}

	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	log.Println("✓ Database connection successful")

	// Migrate the database
	err = DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("Migration failed: ", err)
	}

	log.Println("✓ Database migration completed")
}

// initMySQLDatabase initializes MySQL database
func initMySQLDatabase() (*gorm.DB, error) {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	return db, err
}

// initPostgresDatabase initializes PostgreSQL database
func initPostgresDatabase() (*gorm.DB, error) {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	return db, err
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}

// CloseDatabase closes database connection
func CloseDatabase() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
