package store

import (
	"fmt"
)

type UserStore interface {
	Get(username string) (User, error)
	Create(username, password string) error
}

type User struct {
	Username string
	Password string
}

type InMemoryStore struct {
	users map[string]User
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		users: map[string]User{
			"testuser": {Username: "testuser", Password: "testpass"},
		},
	}
}

func (s *InMemoryStore) Get(username string) (User, error) {
	user, exists := s.users[username]
	if !exists {
		return User{}, fmt.Errorf("user not found")
	}

	return user, nil
}

func (s *InMemoryStore) Create(username, password string) error {
	if _, exists := s.users[username]; exists {
		return fmt.Errorf("user already exists")
	}

	s.users[username] = User{
		Username: username,
		Password: password,
	}
	return nil
}
