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
