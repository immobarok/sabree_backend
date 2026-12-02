package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

const migrationsDir = "migrations/postgres"

func main() {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/migrate <up|down|status|create|baseline> [name]")
	}

	cmd := os.Args[1]

	if cmd == "create" {
		if len(os.Args) < 3 {
			log.Fatal("usage: go run ./cmd/migrate create <name>")
		}
		if err := goose.Create(nil, migrationsDir, os.Args[2], "sql"); err != nil {
			log.Fatal(err)
		}
		return
	}

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		log.Fatal("POSTGRES_DSN is not set")
	}

	connCfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		log.Fatal(err)
	}
	connCfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	db := stdlib.OpenDB(*connCfg)
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}

	switch cmd {
	case "up":
		err = goose.Up(db, migrationsDir)
	case "down":
		err = goose.Down(db, migrationsDir)
	case "status":
		err = goose.Status(db, migrationsDir)
	case "baseline":
		err = baseline(db)
	default:
		log.Fatalf("unknown command: %s", cmd)
	}

	if err != nil {
		log.Fatal(err)
	}
}

func baseline(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS goose_db_version (
			id SERIAL PRIMARY KEY,
			version_id BIGINT NOT NULL,
			is_applied BOOLEAN NOT NULL,
			tstamp TIMESTAMP DEFAULT now()
		);
		INSERT INTO goose_db_version (version_id, is_applied)
		SELECT 0, true WHERE NOT EXISTS (SELECT 1 FROM goose_db_version WHERE version_id = 0);
		INSERT INTO goose_db_version (version_id, is_applied)
		SELECT 1, true WHERE NOT EXISTS (SELECT 1 FROM goose_db_version WHERE version_id = 1);
	`
	if _, err := db.Exec(query); err != nil {
		return err
	}
	fmt.Println("baseline version 1 marked as applied")
	return nil
}
