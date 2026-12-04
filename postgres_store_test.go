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

func TestPostgresAddUser(t *testing.T) {
	err := godotenv.Load()
	if err != nil {
		t.Fatalf("Invalid load godotenv, err: %v", err)
	}

	stringConnecting := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", stringConnecting)
	if err != nil {
		t.Fatalf("Invalid open sql, err: %v", err)
	}
	defer db.Close()

	store := NewPostgresUserStore(db)
	user, err := store.AddUser("Test", 25)
	if err != nil {
		t.Fatalf("AddUser() unexpected error: %v", err)
	}
	defer func() {
		_, err := db.Exec(
			"DELETE FROM users WHERE id = $1",
			user.ID,
		)
		if err != nil {
			t.Errorf("Invalid delete user, err: %v", err)
		}
	}()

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
	err = db.QueryRow(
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
	err := godotenv.Load()
	if err != nil {
		t.Fatalf("Invalid load godotenv, err: %v", err)
	}

	stringConnection := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", stringConnection)
	if err != nil {
		t.Fatalf("Invalid open sql, err: %v", err)
	}
	defer db.Close()

	store := NewPostgresUserStore(db)
	_, err = store.AddUser("", 25)
	if !errors.Is(err, ErrInvalidName) {
		t.Errorf("expected ErrInvalidName, got %v", err)
	}
	_, err = store.AddUser("Alex", -25)
	if !errors.Is(err, ErrInvalidAge) {
		t.Errorf("expected ErrInvalidAge, got %v", err)
	}
	_, err = store.AddUser("Alex", 101)
	if !errors.Is(err, ErrInvalidAge) {
		t.Errorf("expected ErrInvalidAge, got %v", err)
	}
}

func TestPostgresUpdateUser(t *testing.T) {
	err := godotenv.Load()
	if err != nil {
		t.Fatalf("Invalid load godotenv, err: %v", err)
	}

	connectionString := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		t.Fatalf("Invalid open db, err: %v", err)
	}
	store := NewPostgresUserStore(db)
	defer db.Close()

	var id int
	err = store.db.QueryRow(
		"INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id",
		"Test",
		25,
	).Scan(&id)
	if err != nil {
		t.Fatalf("Invalid create test user, err: %v", err)
	}
	defer func() {
		_, err := store.db.Exec(
			"DELETE FROM users WHERE id = $1",
			id,
		)
		if err != nil {
			t.Errorf("Invalid delete user, err: %v", err)
		}
	}()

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
	err := godotenv.Load()
	if err != nil {
		t.Fatalf("Invalid load godotenv, err: %v", err)
	}

	connectionString := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		t.Fatalf("Invalid open sql, err: %v", err)
	}
	defer db.Close()
	store := NewPostgresUserStore(db)

	_, err = store.UpdateUser(-1, "test", 25)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestPostgresUpdateUserIncorrectData(t *testing.T) {
	err := godotenv.Load()
	if err != nil {
		t.Fatalf("Invalid")
	}

	connectionString := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		t.Fatalf("Invalid open sql, err: %v", err)
	}
	store := NewPostgresUserStore(db)
	defer db.Close()

	_, err = store.UpdateUser(1, "", 25)
	if !errors.Is(err, ErrInvalidName) {
		t.Errorf("Unforeseen error: %v", err)
	}

	_, err = store.UpdateUser(1, "Test", 17)
	if !errors.Is(err, ErrInvalidAge) {
		t.Errorf("Unforeseen error: %v", err)
	}

	_, err = store.UpdateUser(1, "Test", 107)
	if !errors.Is(err, ErrInvalidAge) {
		t.Errorf("Unforeseen error: %v", err)
	}
}
