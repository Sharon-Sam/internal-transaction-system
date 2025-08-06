package database

import (
	"fmt"
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func SetupDatabase() *sqlx.DB {

	envPath := os.Getenv("ENV_PATH")
	if envPath == "" {
		envPath = "../.env"
	}

	err := godotenv.Load(envPath)
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	sslMode := os.Getenv("SSL_MODE")

	accountsTable := os.Getenv("ACCOUNTS_TABLE")
	transactionsTable := os.Getenv("TRANSACTIONS_TABLE")

	// Connect to default postgres database first to create target DB
	defaultConnStr := fmt.Sprintf("user=%s password=%s dbname=postgres host=%s port=%s sslmode=%s",
		dbUser, dbPassword, dbHost, dbPort, sslMode)

	db, err := sqlx.Connect("postgres", defaultConnStr)
	if err != nil {
		log.Fatal("Failed to connect to default DB: ", err)
	}

	// Create DB if not exists
	var exists bool
	err = db.Get(&exists, "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", dbName)
	if err != nil {
		log.Fatal("Failed to check DB existence: ", err)
	}

	if !exists {
		_, err = db.Exec("CREATE DATABASE " + dbName)
		if err != nil {
			log.Fatal("Failed to create DB: ", err)
		}
		fmt.Printf("Database %s created.\n", dbName)
	} else {
		fmt.Printf("Database %s already exists.\n", dbName)
	}
	db.Close()

	// Connect to target DB
	connStr := fmt.Sprintf("user=%s password=%s dbname=%s host=%s port=%s sslmode=%s",
		dbUser, dbPassword, dbName, dbHost, dbPort, sslMode)

	db, err = sqlx.Connect("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to target DB: ", err)
	}

	// Create Tables
	schema := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			account_id BIGINT PRIMARY KEY,
			balance NUMERIC(20, 5) NOT NULL CHECK (balance >= 0)
		);

		CREATE TABLE IF NOT EXISTS %s (
			id SERIAL PRIMARY KEY,
			source_account_id BIGINT NOT NULL,
			destination_account_id BIGINT NOT NULL,
			amount NUMERIC(20, 5) NOT NULL CHECK (amount > 0),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (source_account_id) REFERENCES %s(account_id),
			FOREIGN KEY (destination_account_id) REFERENCES %s(account_id)
		);`, accountsTable, transactionsTable, accountsTable, accountsTable)

	_, err = db.Exec(schema)
	if err != nil {
		log.Fatal("Failed to create tables: ", err)
	}

	fmt.Println("Tables ensured.")
	return db
}
