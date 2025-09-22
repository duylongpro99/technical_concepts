package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// User represents a user in the system
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Order represents an order in the system
type Order struct {
	ID     int     `json:"id"`
	UserID int     `json:"user_id"`
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}

// UserService simulates a user microservice
type UserService struct {
	users map[int]User
	mu    sync.RWMutex
}

func NewUserService() *UserService {
	return &UserService{
		users: map[int]User{
			1: {ID: 1, Name: "John Doe", Email: "john@example.com"},
			2: {ID: 2, Name: "Jane Smith", Email: "jane@example.com"},
		},
	}
}

func (us *UserService) GetUser(id int) (User, bool) {
	us.mu.RLock()
	defer us.mu.RUnlock()
	user, exists := us.users[id]
	return user, exists
}

func (us *UserService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, exists := us.GetUser(id)
	if !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// OrderService simulates an order microservice
type OrderService struct {
	orders map[int]Order
	mu     sync.RWMutex
}

func NewOrderService() *OrderService {
	return &OrderService{
		orders: map[int]Order{
			1: {ID: 1, UserID: 1, Amount: 99.99, Status: "completed"},
			2: {ID: 2, UserID: 2, Amount: 149.99, Status: "pending"},
		},
	}
}

func (os *OrderService) GetOrdersByUser(userID int) []Order {
	os.mu.RLock()
	defer os.mu.RUnlock()
	
	var userOrders []Order
	for _, order := range os.orders {
		if order.UserID == userID {
			userOrders = append(userOrders, order)
		}
	}
	return userOrders
}

func (os *OrderService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := os.GetOrdersByUser(userID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

// APIGateway simulates an API Gateway that routes requests
type APIGateway struct {
	userServiceURL  string
	orderServiceURL string
}

func NewAPIGateway(userURL, orderURL string) *APIGateway {
	return &APIGateway{
		userServiceURL:  userURL,
		orderServiceURL: orderURL,
	}
}

func (gw *APIGateway) GetUserProfile(userID int) (map[string]interface{}, error) {
	// Call User Service
	resp, err := http.Get(fmt.Sprintf("%s?id=%d", gw.userServiceURL, userID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service error: %d", resp.StatusCode)
	}

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	// Call Order Service
	resp, err = http.Get(fmt.Sprintf("%s?user_id=%d", gw.orderServiceURL, userID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var orders []Order
	if resp.StatusCode == http.StatusOK {
		json.NewDecoder(resp.Body).Decode(&orders)
	}

	// Aggregate response
	profile := map[string]interface{}{
		"user":   user,
		"orders": orders,
	}

	return profile, nil
}

func (gw *APIGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/profile" {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	profile, err := gw.GetUserProfile(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}

func main() {
	fmt.Println("🏗️ Microservices Architecture Demo")
	fmt.Println("==================================")

	// Create services
	userService := NewUserService()
	orderService := NewOrderService()

	// Start microservices on different ports
	go func() {
		fmt.Println("Starting User Service on :8081")
		log.Fatal(http.ListenAndServe(":8081", userService))
	}()

	go func() {
		fmt.Println("Starting Order Service on :8082")
		log.Fatal(http.ListenAndServe(":8082", orderService))
	}()

	// Wait for services to start
	time.Sleep(1 * time.Second)

	// Create and start API Gateway
	gateway := NewAPIGateway("http://localhost:8081", "http://localhost:8082")
	
	go func() {
		fmt.Println("Starting API Gateway on :8080")
		log.Fatal(http.ListenAndServe(":8080", gateway))
	}()

	// Wait for gateway to start
	time.Sleep(1 * time.Second)

	// Demo the microservices communication
	fmt.Println("\n📡 Testing Microservices Communication:")
	fmt.Println("=====================================")

	// Test individual services
	fmt.Println("\n1. Testing User Service directly:")
	testUserService()

	fmt.Println("\n2. Testing Order Service directly:")
	testOrderService()

	fmt.Println("\n3. Testing API Gateway (aggregated response):")
	testAPIGateway()

	fmt.Println("\n✅ Demo completed! Services are running:")
	fmt.Println("   - User Service: http://localhost:8081")
	fmt.Println("   - Order Service: http://localhost:8082")
	fmt.Println("   - API Gateway: http://localhost:8080")
	fmt.Println("\nPress Ctrl+C to stop all services")

	// Keep the main goroutine alive
	select {}
}

func testUserService() {
	resp, err := http.Get("http://localhost:8081?id=1")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var user User
	json.NewDecoder(resp.Body).Decode(&user)
	fmt.Printf("   User: %+v\n", user)
}

func testOrderService() {
	resp, err := http.Get("http://localhost:8082?user_id=1")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var orders []Order
	json.NewDecoder(resp.Body).Decode(&orders)
	fmt.Printf("   Orders: %+v\n", orders)
}

func testAPIGateway() {
	resp, err := http.Get("http://localhost:8080/profile?user_id=1")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var profile map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&profile)
	fmt.Printf("   Profile: %+v\n", profile)
}