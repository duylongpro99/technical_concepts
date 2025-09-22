package entities

import (
	"errors"
	"time"
)

// User represents the core business entity
type User struct {
	ID       int
	Email    string
	Name     string
	Password string
	Created  time.Time
}

// NewUser creates a new user with validation
func NewUser(email, name, password string) (*User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}
	if name == "" {
		return nil, errors.New("name is required")
	}
	if len(password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	return &User{
		Email:    email,
		Name:     name,
		Password: password,
		Created:  time.Now(),
	}, nil
}

// IsValid checks if user data is valid
func (u *User) IsValid() bool {
	return u.Email != "" && u.Name != "" && len(u.Password) >= 6
}