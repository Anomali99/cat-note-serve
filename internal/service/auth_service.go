package service

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"cat-note-serve/internal/model"
	"cat-note-serve/internal/repository"
)

type AuthService struct {
	repo         *repository.UserRepository
	jwtSecret    []byte
	expiresHours int
}

func NewAuthService(repo *repository.UserRepository, secret string, expiresHours int) *AuthService {
	return &AuthService{
		repo:         repo,
		jwtSecret:    []byte(secret),
		expiresHours: expiresHours,
	}
}

func (s *AuthService) Register(req model.RegisterRequest) (*model.AuthResponse, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))

	if req.Name == "" || req.Username == "" || len(req.Password) < 6 {
		return nil, errors.New("name and username are required, and password must be at least 6 characters")
	}

	// Check if username is already taken
	if _, err := s.repo.FindByUsername(req.Username); err == nil {
		return nil, errors.New("username is already taken")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// First registered user automatically becomes admin, subsequent users become cashier
	count, err := s.repo.CountActiveUsers()
	if err != nil {
		return nil, err
	}
	role := "cashier"
	if count == 0 {
		role = "admin"
	}

	now := time.Now().UnixMilli()
	user := &model.User{
		Name:         req.Name,
		Username:     req.Username,
		PasswordHash: string(hash),
		Role:         role,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *AuthService) Login(req model.LoginRequest) (*model.AuthResponse, error) {
	username := strings.ToLower(strings.TrimSpace(req.Username))
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	if !user.IsActive {
		return nil, errors.New("cashier account is deactivated")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *AuthService) GetProfile(userID int64) (*model.User, error) {
	return s.repo.FindByID(userID)
}

func (s *AuthService) generateToken(user *model.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":  user.ID,
		"name": user.Name,
		"role": user.Role,
		"exp":  time.Now().Add(time.Duration(s.expiresHours) * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}
