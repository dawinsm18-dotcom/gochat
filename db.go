package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PreviousUser struct {
	Username  string    `json:"username"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
}

func connectDB(ctx context.Context) (*pgxpool.Pool, error) {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is not configured")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}

	// Connection pool settings
	config.MaxConns = 5
	config.MinConns = 0
	config.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	fmt.Println("PostgreSQL connected successfully!")

	if err := createUsersTable(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func createUsersTable(ctx context.Context, pool *pgxpool.Pool) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGSERIAL PRIMARY KEY,
		username VARCHAR(50) NOT NULL UNIQUE,
		first_seen TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		last_seen TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	`

	_, err := pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("creating users table failed: %w", err)
	}

	fmt.Println("Users table is ready!")
	return nil
}

func saveUser(ctx context.Context, pool *pgxpool.Pool, username string) error {
	username = strings.TrimSpace(username)

	if username == "" {
		return errors.New("username cannot be empty")
	}

	if len(username) > 50 {
		return errors.New("username cannot exceed 50 characters")
	}

	query := `
	INSERT INTO users (username)
	VALUES ($1)
	ON CONFLICT (username)
	DO UPDATE SET last_seen = NOW();
	`

	_, err := pool.Exec(ctx, query, username)
	if err != nil {
		return fmt.Errorf("saving username failed: %w", err)
	}

	fmt.Println("User saved successfully:", username)
	return nil
}

func getPreviousUsers(ctx context.Context, pool *pgxpool.Pool) ([]PreviousUser, error) {
	query := `
	SELECT username, first_seen, last_seen
	FROM users
	ORDER BY first_seen DESC;
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetching previous users failed: %w", err)
	}
	defer rows.Close()

	users := make([]PreviousUser, 0)

	for rows.Next() {
		var user PreviousUser

		err := rows.Scan(
			&user.Username,
			&user.FirstSeen,
			&user.LastSeen,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning user failed: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading users failed: %w", err)
	}

	return users, nil
}
