package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// InitDB veritabanı bağlantısını başlatır
func InitDB(dbPath string) error {
	// Veritabanı dizinini oluştur
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Veritabanına bağlan
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	// Bağlantıyı test et
	if err := db.Ping(); err != nil {
		return err
	}

	DB = db
	log.Println("Database connected successfully")

	// Tabloları oluştur
	if err := createTables(); err != nil {
		return err
	}

	return nil
}

// createTables gerekli tabloları oluşturur
func createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT,
			google_id TEXT UNIQUE,
			name TEXT,
			picture TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS ssh_connections (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			host TEXT NOT NULL,
			port INTEGER NOT NULL DEFAULT 22,
			username TEXT NOT NULL,
			auth_type TEXT NOT NULL DEFAULT 'password',
			password_encrypted TEXT,
			private_key_encrypted TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)`,
		`CREATE INDEX IF NOT EXISTS idx_users_google_id ON users(google_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ssh_connections_user_id ON ssh_connections(user_id)`,
	}

	for _, query := range queries {
		if _, err := DB.Exec(query); err != nil {
			return err
		}
	}

	log.Println("Database tables created/verified successfully")
	return nil
}

// CloseDB veritabanı bağlantısını kapatır
func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
