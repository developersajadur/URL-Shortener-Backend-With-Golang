package postgres_db

import (
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"log"
	"time"
)

var DB *sqlx.DB

func ConnectDB(dsn string) error {

	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		return err
	}

	// Connection pool tuning (important)
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	// Verify connection
	if err := db.Ping(); err != nil {
		return err
	}

	DB = db
	log.Println("✅ PostgreSQL connected using pgx + sqlx")
	return nil
}
