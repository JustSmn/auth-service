package store

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

type PostgreSQLStore struct {
	db *sql.DB
}

func NewPostgreSQLStore(db *sql.DB) *PostgreSQLStore {
	return &PostgreSQLStore{db: db}
}

func (s *PostgreSQLStore) Get(username string) (User, error) {
	var user User
	query := `SELECT username, password_hash FROM users WHERE username = $1`

	err := s.db.QueryRow(query, username).Scan(&user.Username, &user.Password)
	if errors.Is(err, sql.ErrNoRows) {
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
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			//Код ошибки 23505 в PostgreSQL означает
			//«дублирующее значение ключа нарушает уникальное ограничение».
			//Это сообщение появляется при попытке вставить значение в столбец, которое уже существует.
			return fmt.Errorf("user already exists")
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *PostgreSQLStore) Close() error {
	return s.db.Close()
}
