package main

import (
	"clean-architecture/frameworks"
	"clean-architecture/interfaces"
	"clean-architecture/usecases"
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Dependency injection from outer to inner layers
	userRepo := frameworks.NewMemoryUserRepository()
	userService := usecases.NewUserService(userRepo)
	userController := interfaces.NewUserController(userService)

	// Setup HTTP routes
	http.HandleFunc("/users", userController.CreateUser)

	fmt.Println("Clean Architecture Demo Server")
	fmt.Println("POST /users - Create a user")
	fmt.Println("Server running on :8080")

	// Test the architecture
	testCleanArchitecture(userService)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func testCleanArchitecture(userService *usecases.UserService) {
	fmt.Println("\n=== Testing Clean Architecture ===")

	// Test user creation
	user, err := userService.CreateUser("test@example.com", "Test User", "password123")
	if err != nil {
		fmt.Printf("Error creating user: %v\n", err)
		return
	}
	fmt.Printf("Created user: %+v\n", user)

	// Test user retrieval
	foundUser, err := userService.GetUserByEmail("test@example.com")
	if err != nil {
		fmt.Printf("Error finding user: %v\n", err)
		return
	}
	fmt.Printf("Found user: %+v\n", foundUser)

	// Test duplicate user creation
	_, err = userService.CreateUser("test@example.com", "Another User", "password456")
	if err != nil {
		fmt.Printf("Expected error for duplicate user: %v\n", err)
	}

	fmt.Println("=== Clean Architecture Test Complete ===\n")
}