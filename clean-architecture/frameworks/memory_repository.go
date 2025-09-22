package frameworks

import (
	"clean-architecture/entities"
	"errors"
)

// MemoryUserRepository implements UserRepository using in-memory storage
type MemoryUserRepository struct {
	users  map[string]*entities.User
	nextID int
}

// NewMemoryUserRepository creates a new in-memory user repository
func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		users:  make(map[string]*entities.User),
		nextID: 1,
	}
}

// Save stores a user in memory
func (r *MemoryUserRepository) Save(user *entities.User) error {
	if user.ID == 0 {
		user.ID = r.nextID
		r.nextID++
	}
	r.users[user.Email] = user
	return nil
}

// FindByEmail finds a user by email
func (r *MemoryUserRepository) FindByEmail(email string) (*entities.User, error) {
	user, exists := r.users[email]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}