package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq" // PostgreSQL driver
)

type Config struct {
	User string
	Password string
	DBName string
	Host string
	Port int
}

// открывает соединение с PostgreSQL
func NewConnection(cfg *Config) (*sql.DB, error) {
	// Формируем строку подключения
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%d sslmode=disable",
		cfg.User, cfg.Password, cfg.DBName, cfg.Host, cfg.Port,
	)

	// Открываем подключение
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open DB connection: %w", err)
	}

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL database")
	return db, nil
}