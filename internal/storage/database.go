package storage

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB(filepath string) {
	var err error

	DB, err = sql.Open("sqlite", filepath)
	if err != nil {
		log.Fatalf("Siuuu! Database connection failed: %v", err)
	}

	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		public_id TEXT PRIMARY KEY,
		public_key TEXT,
		public_salt TEXT,
		auth_verifier TEXT,
		last_state_hash TEXT,
		last_sequence_id INTEGER,
		support_hash TEXT,
		is_locked BOOLEAN,
		created_at DATETIME
	);`

	_, err = DB.Exec(createUsersTable)
	if err != nil {
		log.Fatalf("Failed to build the users table: %v", err)
	}

	createUTXOTable := `
	CREATE TABLE IF NOT EXISTS utxo_commitments (
		id TEXT PRIMARY KEY,
		commitment_hash TEXT UNIQUE NOT NULL,
		ephemeral_key TEXT,
		created_at DATETIME
	);`

	_, err = DB.Exec(createUTXOTable)
	if err != nil {
		log.Fatalf("Failed to build the utxo_commitments table: %v", err)
	}

	createNullifiersTable := `
	CREATE TABLE IF NOT EXISTS nullifiers (
		hash TEXT PRIMARY KEY,
		spent_at INTEGER NOT NULL
	);`

	_, err = DB.Exec(createNullifiersTable)
	if err != nil {
		log.Fatalf("Failed to build the nullifiers table: %v", err)
	}

	log.Println("Siuuu! Privacy database initialized successfully at:", filepath)
}
