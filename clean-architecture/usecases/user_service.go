package usecases

import (
	"clean-architecture/entities"
	"errors"
)

// UserRepository defines the contract for user data access
type UserRepository interface {
	Save(user *entities.User) error
	FindByEmail(email string) (*entities.User, error)
}

// UserService handles user-related business logic
type UserService struct {
	repo UserRepository
}

// NewUserService creates a new user service
func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(email, name, password string) (*entities.User, error) {
	// Check if user already exists
	existing, _ := s.repo.FindByEmail(email)
	if existing != nil {
		return nil, errors.New("user already exists")
	}

	// Create new user entity
	user, err := entities.NewUser(email, name, password)
	if err != nil {
		return nil, err
	}

	// Save user
	if err := s.repo.Save(user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(email string) (*entities.User, error) {
	return s.repo.FindByEmail(email)
}