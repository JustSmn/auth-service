package service

import (
	"auth-service/internal/store"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type UserService interface {
	ValidateCredentials(username, password string) (bool, error)
	GenerateToken(username string) (string, error)
	RefreshToken(token string) (string, error)
	CreateUser(username, password string) error
}

type UserServiceImpl struct {
	Store     store.UserStore
	JWTSecret string
}

func (s *UserServiceImpl) ValidateCredentials(username, password string) (bool, error) {
	user, err := s.Store.Get(username)
	if err != nil {
		return false, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	return err == nil, nil
}

func (s *UserServiceImpl) CreateUser(username, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	return s.Store.Create(username, string(hashedPassword))
}

func (s *UserServiceImpl) GenerateToken(username string) (string, error) {
	claims := jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("Failed to sign token: %w", err)
	}

	return signedToken, nil
}

func (s *UserServiceImpl) RefreshToken(tokenString string) (string, error) {
	//Проверка старого токена
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Проверка тот ли алгоритм был использован?
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.JWTSecret), nil
	})

	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}
	if !token.Valid {
		return "", jwt.ErrTokenInvalidClaims
	}

	//Достаем username из токена
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", jwt.ErrTokenInvalidClaims
	}
	username, ok := claims["username"].(string)
	if !ok {
		return "", fmt.Errorf("username claim not found or invalid")
	}

	newToken, err := s.GenerateToken(username)
	if err != nil {
		return "", fmt.Errorf("Failed to create new token: %w", err)
	}

	return newToken, nil
}
