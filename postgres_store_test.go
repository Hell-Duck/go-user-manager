package main

import (
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

func setupTestStore(t *testing.T) *PostgresUserStore {
	t.Helper()

	err := godotenv.Load()
	if err != nil {
		t.Fatalf("Invalid load godotenv, err: %v", err)
	}

	connectionString := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		t.Fatalf("failed to open database, err: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close database, err: %v", err)
		}
	})
	err = db.Ping()
	if err != nil {
		t.Fatalf("feiled to ping database, err: %v", err)
	}
	return NewPostgresUserStore(db)
}

func deleteTestUser(t *testing.T, store *PostgresUserStore, id int) {
	t.Helper()

	_, err := store.db.Exec(
		"DELETE FROM users WHERE id = $1",
		id,
	)
	if err != nil {
		t.Errorf("Invalid detete user, err: %v", err)
	}
}

func createTestUser(t *testing.T, store *PostgresUserStore, name string, age int) (id int) {
	t.Helper()

	err := store.db.QueryRow(
		"INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id",
		name,
		age,
	).Scan(&id)
	if err != nil {
		t.Fatalf("Invalid created test user, err: %v", err)
	}
	t.Cleanup(func() {
		deleteTestUser(t, store, id)
	})
	return id
}

func TestPostgresGetUser(t *testing.T) {
	store := setupTestStore(t)
	id := createTestUser(t, store, "TestUser", 25)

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
	store := setupTestStore(t)
	_, err := store.GetUser(-1)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("Exected user not found, got %v", err)
	}
}

func TestPostgresAddUser(t *testing.T) {
	store := setupTestStore(t)
	user, err := store.AddUser("Test", 25)
	if err != nil {
		t.Fatalf("AddUser() unexpected error: %v", err)
	}
	defer deleteTestUser(t, store, user.ID)

	if user.Name != "Test" {
		t.Fatalf("Expected name Test, got %s", user.Name)
	}
	if user.Age != 25 {
		t.Fatalf("Expected age 25, got %d", user.Age)
	}
	if user.ID <= 0 {
		t.Fatalf("Expected id > 0, got %d", user.ID)
	}

	var name string
	var age int
	err = store.db.QueryRow(
		"SELECT name, age FROM users WHERE id = $1",
		user.ID,
	).Scan(&name, &age)
	if err != nil {
		t.Fatalf("Invalid select user, err: %v", err)
	}
	if user.Name != name || user.Age != age {
		t.Fatalf("Expected name Test, age 25, got %s, %d", name, age)
	}

}

func TestPostgresAddUserInvalidData(t *testing.T) {
	store := setupTestStore(t)

	_, err := store.AddUser("", 25)
	if !errors.Is(err, ErrInvalidName) {
		t.Errorf("expected ErrInvalidName, got %v", err)
	}
	_, err = store.AddUser("Alex", 17)
	if !errors.Is(err, ErrInvalidAge) {
		t.Errorf("expected ErrInvalidAge, got %v", err)
	}
	_, err = store.AddUser("Alex", 101)
	if !errors.Is(err, ErrInvalidAge) {
		t.Errorf("expected ErrInvalidAge, got %v", err)
	}
}

func TestPostgresUpdateUser(t *testing.T) {
	store := setupTestStore(t)

	id := createTestUser(t, store, "Test", 25)

	user, err := store.UpdateUser(id, "UpTest", 52)
	if err != nil {
		t.Fatalf("Invalid update, err: %v", err)
	}

	var selectUser User
	err = store.db.QueryRow(
		"SELECT id, name, age FROM users WHERE id = $1",
		id,
	).Scan(&selectUser.ID, &selectUser.Name, &selectUser.Age)
	if err != nil {
		t.Fatalf("Invalid select user, err: %v", err)
	}

	if selectUser.ID != id || selectUser.Name != "UpTest" || selectUser.Age != 52 {
		t.Fatalf("database: expected id %d, name Uptest, age 52, got %d, %s, %d", id, selectUser.ID, selectUser.Name, selectUser.Age)
	}
	if user.ID != id || user.Name != "UpTest" || user.Age != 52 {
		t.Fatalf("UpdateUser: expected id %d, name Uptest, age 52, got %d, %s, %d", id, user.ID, user.Name, user.Age)
	}
}

func TestPostgresUpdateUserNotFound(t *testing.T) {
	store := setupTestStore(t)

	_, err := store.UpdateUser(-1, "test", 25)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestPostgresUpdateUserIncorrectData(t *testing.T) {
	store := setupTestStore(t)
	id := createTestUser(t, store, "Test", 25)
	_, err := store.UpdateUser(id, "", 25)
	if !errors.Is(err, ErrInvalidName) {
		t.Errorf("Unforeseen error: %v", err)
	}

	_, err = store.UpdateUser(id, "Test", 17)
	if !errors.Is(err, ErrInvalidAge) {
		t.Errorf("Unforeseen error: %v", err)
	}

	_, err = store.UpdateUser(id, "Test", 101)
	if !errors.Is(err, ErrInvalidAge) {
		t.Errorf("Unforeseen error: %v", err)
	}
}
