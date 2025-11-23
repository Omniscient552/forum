package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// Подключение к базе данных SQLite
func ConnectionToDatabase(dbName string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		return nil, err
	}

	// Проверка соединения
	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

// Выполняет миграции базы данных
func RunMigrations(db *sql.DB) error {
	fileName := filepath.Join("migrations", "001_init.sql")

	// Чтение SQL-скрипта
	file, err := os.ReadFile(fileName)
	if err != nil {
		log.Printf("Error reading migration file %s: %v", fileName, err)
		return err
	}

	// Проверка существования таблицы migrations
	var tableName string
	err = db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='migrations';`).Scan(&tableName)
	if err == sql.ErrNoRows {
		log.Printf("Table migrations not found, running migration")
	} else if err != nil {
		log.Printf("Error checking migrations table: %v", err)
		return err
	} else {
		// Проверка выполнения миграции
		var migrationName string
		err = db.QueryRow(`SELECT name FROM migrations WHERE name = '001_init.sql';`).Scan(&migrationName)
		if err == sql.ErrNoRows {
			log.Printf("Migration 001_init.sql not found, running migration")
		} else if err != nil {
			log.Printf("Error checking migration: %v", err)
			return err
		} else {
			log.Printf("Migration 001_init.sql already completed")
			return nil
		}
	}

	// Выполнение миграции
	_, err = db.Exec(string(file))
	if err != nil {
		log.Printf("Error while running migration %s: %v", fileName, err)
		return err
	}

	// Записывает миграцию в migrations
	_, err = db.Exec(`INSERT INTO migrations (name) VALUES ('001_init.sql');`)
	if err != nil {
		log.Printf("Error adding entry to migrations: %v", err)
		return err
	}

	log.Printf("Migration 001_init.sql completed successfully")
	return nil
}
