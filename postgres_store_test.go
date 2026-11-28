package main

import (
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

func TestPostgresGetUser(t *testing.T) {
	err := godotenv.Load()
	if err != nil {
		t.Fatal(err)
	}

	connectionString := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		t.Fatalf("Invalid open db, err: %v", err)
	}
	defer db.Close()

	var id int
	err = db.QueryRow(
		"INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id",
		"TestUser",
		25,
	).Scan(&id)
	if err != nil {
		t.Fatalf("Invalid created test user, err: %v", err)
	}
	defer func() {
		_, err := db.Exec(
			"DELETE FROM users WHERE id = $1",
			id,
		)
		if err != nil {
			t.Errorf("Invalid detete user, err: %v", err)
		}
	}()

	store := NewPostgresUserStore(db)
	user, err := store.GetUser(id)
	if err != nil {
		t.Fatalf("Invalid get user, err: %v", err)
	}

	if user.ID != id {
		t.Fatalf("Expected id %d, got %d", id, user.ID)
	}
	if user.Name != "TestUser" {
		t.Fatalf("Expexted name TestUser, got %s", user.Name)
	}
	if user.Age != 25 {
		t.Fatalf("Expexted age 25, got %d", user.Age)
	}
}

func TestPostgresGetUserNotFound(t *testing.T) {
	err := godotenv.Load()
	if err != nil {
		t.Fatalf("Invalid load godotenv, err: %v", err)
	}

	stringConection := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", stringConection)
	if err != nil {
		t.Fatalf("Invalid open db, err: %v", err)
	}
	defer db.Close()

	store := NewPostgresUserStore(db)
	_, err = store.GetUser(-1)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("Exected user not found, got %v", err)
	}
}
