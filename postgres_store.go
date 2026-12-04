package main

import (
	"database/sql"
	"errors"
)

type PostgresUserStore struct {
	db *sql.DB
}

func NewPostgresUserStore(db *sql.DB) *PostgresUserStore {
	return &PostgresUserStore{db: db}
}

func (store *PostgresUserStore) GetUser(id int) (User, error) {
	row := store.db.QueryRow("SELECT id, name, age FROM users WHERE id = $1", id)
	var user User
	err := row.Scan(&user.ID, &user.Name, &user.Age)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}
	return user, nil
}

func (store *PostgresUserStore) AddUser(name string, age int) (User, error) {
	if name == "" {
		return User{}, ErrInvalidName
	}
	if age < 18 || age > 100 {
		return User{}, ErrInvalidAge
	}

	var user User
	err := store.db.QueryRow(
		"INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id, name, age",
		name,
		age,
	).Scan(&user.ID, &user.Name, &user.Age)
	if err != nil {
		return User{}, err
	}
	return user, nil
}

func (store *PostgresUserStore) UpdateUser(id int, name string, age int) (User, error) {
	if name == "" {
		return User{}, ErrInvalidName
	}
	if age < 18 || age > 100 {
		return User{}, ErrInvalidAge
	}

	var user User
	err := store.db.QueryRow(
		"UPDATE users SET name = $1, age = $2 WHERE id = $3 RETURNING name, age, id",
		name,
		age,
		id,
	).Scan(&user.Name, &user.Age, &user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}
	return user, nil
}
