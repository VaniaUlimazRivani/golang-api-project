package services

import (
	"errors"
	"log"
	"os"
	"time"

	"golang-api-project/models"
	"golang-api-project/repositories"
	"golang-api-project/utils"
	"github.com/golang-jwt/jwt/v5"
)

// UserService defines the user service interface
type UserService interface {
	Register(req *models.RegisterRequest) (*models.User, error)
	Login(req *models.LoginRequest) (*models.LoginResponse, error)
	GetAll() ([]models.User, error)
	GetByID(id uint) (*models.User, error)
	Update(id uint, req *models.UpdateUserRequest) (*models.User, error)
	Delete(id uint) error
	ChangePassword(id uint, req *models.ChangePasswordRequest) error
}

// UserServiceImpl implements UserService
type UserServiceImpl struct {
	repo repositories.UserRepository
}

// NewUserService creates a new user service
func NewUserService(repo repositories.UserRepository) UserService {
	return &UserServiceImpl{repo: repo}
}

// Register creates a new user account
func (s *UserServiceImpl) Register(req *models.RegisterRequest) (*models.User, error) {
	// Check if email already exists
	existingUser, _ := s.repo.GetByEmail(req.Email)
	if existingUser != nil {
		log.Printf("Email already registered: %s", req.Email)
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		Phone:    req.Phone,
	}

	err = s.repo.Create(user)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		return nil, errors.New("failed to create user")
	}

	// Clear password from response
	user.Password = ""
	return user, nil
}

// Login authenticates a user
func (s *UserServiceImpl) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	// Get user by email
	user, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		log.Printf("User not found: %s", req.Email)
		return nil, errors.New("invalid email or password")
	}

	// Verify password
	if !utils.ComparePassword(user.Password, req.Password) {
		log.Printf("Invalid password for user: %s", req.Email)
		return nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, err := generateJWT(user.ID)
	if err != nil {
		log.Printf("Error generating JWT: %v", err)
		return nil, errors.New("failed to generate token")
	}

	// Clear password from response
	user.Password = ""

	return &models.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

// GetAll retrieves all users
func (s *UserServiceImpl) GetAll() ([]models.User, error) {
	users, err := s.repo.GetAll()
	if err != nil {
		log.Printf("Error getting all users: %v", err)
		return nil, errors.New("failed to get users")
	}

	// Clear passwords from response
	for i := range users {
		users[i].Password = ""
	}

	return users, nil
}

// GetByID retrieves a user by ID
func (s *UserServiceImpl) GetByID(id uint) (*models.User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		log.Printf("User not found: %d", id)
		return nil, errors.New("user not found")
	}

	// Clear password from response
	user.Password = ""
	return user, nil
}

// Update updates a user
func (s *UserServiceImpl) Update(id uint, req *models.UpdateUserRequest) (*models.User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		log.Printf("User not found: %d", id)
		return nil, errors.New("user not found")
	}

	// Update fields
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Address != "" {
		user.Address = req.Address
	}

	err = s.repo.Update(user)
	if err != nil {
		log.Printf("Error updating user: %v", err)
		return nil, errors.New("failed to update user")
	}

	// Clear password from response
	user.Password = ""
	return user, nil
}

// Delete deletes a user
func (s *UserServiceImpl) Delete(id uint) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		log.Printf("User not found: %d", id)
		return errors.New("user not found")
	}

	err = s.repo.Delete(id)
	if err != nil {
		log.Printf("Error deleting user: %v", err)
		return errors.New("failed to delete user")
	}

	return nil
}

// ChangePassword changes user password
func (s *UserServiceImpl) ChangePassword(id uint, req *models.ChangePasswordRequest) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		log.Printf("User not found: %d", id)
		return errors.New("user not found")
	}

	// Verify old password
	if !utils.ComparePassword(user.Password, req.OldPassword) {
		log.Printf("Invalid old password for user: %d", id)
		return errors.New("invalid old password")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return errors.New("failed to hash password")
	}

	// Update password
	user.Password = hashedPassword
	err = s.repo.Update(user)
	if err != nil {
		log.Printf("Error updating password: %v", err)
		return errors.New("failed to update password")
	}

	return nil
}

// generateJWT generates a JWT token
func generateJWT(userID uint) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your_secret_key_change_in_production"
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
