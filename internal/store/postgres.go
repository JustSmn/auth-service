package store

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

type PostgreSQLStore struct {
	db *sql.DB
}

func NewPostgreSQLStore(dsn string) (*PostgreSQLStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgreSQLStore{db: db}, nil
}

func (s *PostgreSQLStore) Get(username string) (User, error) {
	var user User
	query := `SELECT username, password_hash FROM users WHERE username = $1`

	err := s.db.QueryRow(query, username).Scan(&user.Username, &user.Password)
	if err == sql.ErrNoRows {
		return User{}, fmt.Errorf("user not found")
	}

	if err != nil {
		return User{}, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (s *PostgreSQLStore) Create(username, password string) error {
	query := `INSERT INTO users (username, password_hash) VALUES ($1, $2)`

	_, err := s.db.Exec(query, username, password)
	if err != nil {
		if err.Error() == "pq: duplicate key value violates unique constraint \"users_username_key\"" {
			return fmt.Errorf("user already exists")
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *PostgreSQLStore) Close() error {
	return s.db.Close()
}
