package db

import (
	"database/sql"
	"fmt"
	"log"

	"pgperf/config"

	_ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		config.PGHost, config.PGPort, config.PGUser, config.PGPassword, config.PGDBName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL")
	return db, nil
}

func CreateTestTable(db *sql.DB) error {
	// Create performance_test table
	query1 := `
    CREATE TABLE IF NOT EXISTS performance_test (
        id SERIAL PRIMARY KEY,
        data TEXT NOT NULL,
        created_at TIMESTAMP DEFAULT NOW()
    );
    `
	_, err := db.Exec(query1)
	if err != nil {
		return fmt.Errorf("failed to create performance_test table: %w", err)
	}
	log.Println("Test table 'performance_test' ready")

	// Create performance_test_meta table for join, aggregation, and OLAP queries
	query2 := `
    CREATE TABLE IF NOT EXISTS performance_test_meta (
        id SERIAL PRIMARY KEY,
        performance_test_id INT REFERENCES performance_test(id) ON DELETE CASCADE,
        category TEXT NOT NULL,
        value INT NOT NULL,
        created_at TIMESTAMP DEFAULT NOW()
    );
    `
	_, err = db.Exec(query2)
	if err != nil {
		return fmt.Errorf("failed to create performance_test_meta table: %w", err)
	}
	log.Println("Test table 'performance_test_meta' ready")

	return nil
}
