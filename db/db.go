package db

import (
	"database/sql"
	"log"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"gotask/config"
	"gotask/models"
)

var DB *gorm.DB

func Connect(cfg config.Config) {
	ensureDatabaseExists(cfg)

	var err error

	DB, err = gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}

	if err := DB.AutoMigrate(&models.User{}, &models.Task{}); err != nil {
		log.Fatal("database migration failed: ", err)
	}

	log.Println("mysql connected and migrations applied")
}

func ensureDatabaseExists(cfg config.Config) {
	serverDB, err := sql.Open("mysql", cfg.ServerDSN())
	if err != nil {
		log.Fatal("failed to connect to mysql server: ", err)
	}
	defer serverDB.Close()

	if err := serverDB.Ping(); err != nil {
		log.Fatal("failed to ping mysql server: ", err)
	}

	query := "CREATE DATABASE IF NOT EXISTS " + quoteIdentifier(cfg.DBName) + " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
	if _, err := serverDB.Exec(query); err != nil {
		log.Fatal("failed to create database if not exists: ", err)
	}
}

func quoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
