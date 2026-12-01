package main

import (
	"context"
	"testing"
	"time"
)

func TestDatabasePersistence(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	pool, err := connectDB(ctx)
	if err != nil {
		t.Fatalf("DATABASE CONNECTION FAILED: %v", err)
	}
	defer pool.Close()

	testUsername := "gochat_database_test"

	// Insert diagnostic username
	if err := saveUser(ctx, pool, testUsername); err != nil {
		t.Fatalf("INSERT FAILED: %v", err)
	}

	// Clean up the diagnostic record even if a later assertion fails
	defer func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE username = $1",
			testUsername,
		)
		if err != nil {
			t.Logf("Could not clean up test user: %v", err)
		}
	}()

	// Retrieve usernames
	users, err := getPreviousUsers(ctx, pool)
	if err != nil {
		t.Fatalf("SELECT FAILED: %v", err)
	}

	found := false

	for _, user := range users {
		if user.Username == testUsername {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("INSERT SUCCEEDED BUT USER WAS NOT FOUND")
	}

	t.Log("DATABASE PERSISTENCE TEST PASSED")
}
