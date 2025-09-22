package interfaces

import (
	"clean-architecture/usecases"
	"encoding/json"
	"net/http"
)

// UserController handles HTTP requests for users
type UserController struct {
	userService *usecases.UserService
}

// NewUserController creates a new user controller
func NewUserController(userService *usecases.UserService) *UserController {
	return &UserController{userService: userService}
}

// CreateUser handles user creation requests
func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := c.userService.CreateUser(req.Email, req.Name, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    user.ID,
		"email": user.Email,
		"name":  user.Name,
	})
}