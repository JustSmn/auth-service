package service

import (
	"context"
	"fmt"
	"github.com/JustSmn/auth-service/internal/store"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type UserService interface {
	ValidateCredentials(ctx context.Context, username, password string) (bool, error)
	GenerateToken(ctx context.Context, username string) (string, error)
	RefreshToken(ctx context.Context, token string) (string, error)
	CreateUser(ctx context.Context, username, password string) error
}

type TokenClaims struct {
	jwt.RegisteredClaims
	Username string `json:"username"`
}

type UserServiceImpl struct {
	Store     store.UserStore
	JWTSecret string
}

func (s *UserServiceImpl) ValidateCredentials(ctx context.Context, username, password string) (bool, error) {
	user, err := s.Store.Get(username)
	if err != nil {
		return false, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)
	if err != nil {
		return false, nil // ..., nil тк это не ошибка, просто не совпал пароль
	}

	return true, nil
}

func (s *UserServiceImpl) CreateUser(ctx context.Context, username, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	if err := s.Store.Create(username, string(hashedPassword)); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *UserServiceImpl) GenerateToken(ctx context.Context, username string) (string, error) {
	claims := &TokenClaims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, nil
}

func (s *UserServiceImpl) RefreshToken(ctx context.Context, tokenString string) (string, error) {
	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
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

	username := claims.Username
	if username == "" {
		return "", fmt.Errorf("username claim not found")
	}

	newToken, err := s.GenerateToken(ctx, username)
	if err != nil {
		return "", fmt.Errorf("failed to create new token: %w", err)
	}

	return newToken, nil
}
