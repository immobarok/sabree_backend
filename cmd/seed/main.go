package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"sabree/internal/infrastructure/database/postgres"
	"sabree/pkg/security"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		log.Fatal("POSTGRES_DSN is not set")
	}

	email := envOr("SEED_ADMIN_EMAIL", "admin@sabre.local")
	password := envOr("SEED_ADMIN_PASSWORD", "Admin@12345")
	fullName := envOr("SEED_ADMIN_NAME", "SABRE Admin")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := postgres.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	hash, err := security.HashPassword(password)
	if err != nil {
		log.Fatal(err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback(ctx)

	var orgID string
	err = tx.QueryRow(ctx, `
		INSERT INTO organizations (name, slug, kind, billing_email)
		VALUES ('SABRE', 'sabre', 'sabre_internal', $1)
		ON CONFLICT (slug) DO UPDATE SET updated_at = now()
		RETURNING id
	`, email).Scan(&orgID)
	if err != nil {
		log.Fatalf("seed organization: %v", err)
	}

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, full_name, job_title, is_sabre_staff)
		VALUES ($1, $2, $3, 'System Administrator', true)
		ON CONFLICT (email) DO UPDATE SET updated_at = now()
		RETURNING id
	`, email, hash, fullName).Scan(&userID)
	if err != nil {
		log.Fatalf("seed admin user: %v", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO organization_members (organization_id, user_id, is_org_owner)
		VALUES ($1, $2, true)
		ON CONFLICT (organization_id, user_id) DO NOTHING
	`, orgID, userID)
	if err != nil {
		log.Fatalf("seed organization member: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("commit seed: %v", err)
	}

	fmt.Printf("seed complete | org=%s user=%s email=%s\n", orgID, userID, email)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
