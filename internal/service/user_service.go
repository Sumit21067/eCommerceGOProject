package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"ecommerce-go/internal/middleware"
	"ecommerce-go/internal/model"
	"ecommerce-go/internal/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// 1. Register hashes the password and creates a new user
func (s *UserService) Register(name, email, password string) (model.User, error) {
	if name == "" || email == "" || len(password) < 6 {
		return model.User{}, errors.New("name, email, and password (min 6 chars) are required")
	}

	// Scramble the password using bcrypt
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, err
	}

	user := model.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hashedBytes),
		Role:         "customer",
	}

	return s.repo.Create(user)
}

// 2. Login checks email + password and returns a JWT token string
func (s *UserService) Login(email, password string) (string, error) {
	// Find user in MySQL by email
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// Compare the plain password with the scrambled hash in MySQL
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// Create a JWT token containing User ID and Role, valid for 24 hours
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	return token.SignedString(middleware.JwtSecret)
}
