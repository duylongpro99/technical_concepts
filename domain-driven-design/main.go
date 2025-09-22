package main

import (
	"fmt"
	"time"
)

// Value Objects - immutable objects defined by their attributes
type Money struct {
	Amount   float64
	Currency string
}

func NewMoney(amount float64, currency string) Money {
	return Money{Amount: amount, Currency: currency}
}

func (m Money) Add(other Money) Money {
	if m.Currency != other.Currency {
		panic("Cannot add different currencies")
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}
}

type Address struct {
	Street  string
	City    string
	Country string
}

// Entity - has identity and lifecycle
type Customer struct {
	ID    string
	Name  string
	Email string
}

func NewCustomer(id, name, email string) *Customer {
	return &Customer{ID: id, Name: name, Email: email}
}

// Entity with business behavior
type Product struct {
	ID    string
	Name  string
	Price Money
	Stock int
}

func NewProduct(id, name string, price Money, stock int) *Product {
	return &Product{ID: id, Name: name, Price: price, Stock: stock}
}

func (p *Product) IsAvailable(quantity int) bool {
	return p.Stock >= quantity
}

func (p *Product) ReserveStock(quantity int) error {
	if !p.IsAvailable(quantity) {
		return fmt.Errorf("insufficient stock: requested %d, available %d", quantity, p.Stock)
	}
	p.Stock -= quantity
	return nil
}

// Aggregate Root - maintains consistency boundary
type Order struct {
	ID         string
	CustomerID string
	Items      []OrderItem
	Status     OrderStatus
	Total      Money
	CreatedAt  time.Time
}

type OrderItem struct {
	ProductID string
	Quantity  int
	Price     Money
}

type OrderStatus string

const (
	OrderPending   OrderStatus = "PENDING"
	OrderConfirmed OrderStatus = "CONFIRMED"
	OrderShipped   OrderStatus = "SHIPPED"
	OrderDelivered OrderStatus = "DELIVERED"
	OrderCancelled OrderStatus = "CANCELLED"
)

func NewOrder(id, customerID string) *Order {
	return &Order{
		ID:         id,
		CustomerID: customerID,
		Items:      make([]OrderItem, 0),
		Status:     OrderPending,
		Total:      NewMoney(0, "USD"),
		CreatedAt:  time.Now(),
	}
}

// Business logic encapsulated in the aggregate
func (o *Order) AddItem(productID string, quantity int, price Money) error {
	if o.Status != OrderPending {
		return fmt.Errorf("cannot add items to order with status %s", o.Status)
	}

	// Check if item already exists
	for i, item := range o.Items {
		if item.ProductID == productID {
			o.Items[i].Quantity += quantity
			o.recalculateTotal()
			return nil
		}
	}

	// Add new item
	o.Items = append(o.Items, OrderItem{
		ProductID: productID,
		Quantity:  quantity,
		Price:     price,
	})
	o.recalculateTotal()
	return nil
}

func (o *Order) Confirm() error {
	if o.Status != OrderPending {
		return fmt.Errorf("cannot confirm order with status %s", o.Status)
	}
	if len(o.Items) == 0 {
		return fmt.Errorf("cannot confirm empty order")
	}
	o.Status = OrderConfirmed
	return nil
}

func (o *Order) Cancel() error {
	if o.Status == OrderShipped || o.Status == OrderDelivered {
		return fmt.Errorf("cannot cancel order with status %s", o.Status)
	}
	o.Status = OrderCancelled
	return nil
}

func (o *Order) recalculateTotal() {
	total := NewMoney(0, "USD")
	for _, item := range o.Items {
		itemTotal := NewMoney(item.Price.Amount*float64(item.Quantity), item.Price.Currency)
		total = total.Add(itemTotal)
	}
	o.Total = total
}

// Domain Service - stateless business logic that doesn't belong to entities
type OrderService struct {
	productRepo ProductRepository
}

func NewOrderService(productRepo ProductRepository) *OrderService {
	return &OrderService{productRepo: productRepo}
}

func (s *OrderService) ProcessOrder(order *Order) error {
	// Validate inventory for all items
	for _, item := range order.Items {
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return fmt.Errorf("product not found: %s", item.ProductID)
		}

		if !product.IsAvailable(item.Quantity) {
			return fmt.Errorf("insufficient stock for product %s", item.ProductID)
		}
	}

	// Reserve stock for all items
	for _, item := range order.Items {
		product, _ := s.productRepo.FindByID(item.ProductID)
		if err := product.ReserveStock(item.Quantity); err != nil {
			return err
		}
		s.productRepo.Save(product)
	}

	return order.Confirm()
}

// Repository Interface - defines contract for data access
type ProductRepository interface {
	FindByID(id string) (*Product, error)
	Save(product *Product) error
}

type OrderRepository interface {
	FindByID(id string) (*Order, error)
	Save(order *Order) error
	FindByCustomerID(customerID string) ([]*Order, error)
}

// In-memory implementation for demo
type InMemoryProductRepository struct {
	products map[string]*Product
}

func NewInMemoryProductRepository() *InMemoryProductRepository {
	return &InMemoryProductRepository{
		products: make(map[string]*Product),
	}
}

func (r *InMemoryProductRepository) FindByID(id string) (*Product, error) {
	product, exists := r.products[id]
	if !exists {
		return nil, fmt.Errorf("product not found: %s", id)
	}
	return product, nil
}

func (r *InMemoryProductRepository) Save(product *Product) error {
	r.products[product.ID] = product
	return nil
}

type InMemoryOrderRepository struct {
	orders map[string]*Order
}

func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders: make(map[string]*Order),
	}
}

func (r *InMemoryOrderRepository) FindByID(id string) (*Order, error) {
	order, exists := r.orders[id]
	if !exists {
		return nil, fmt.Errorf("order not found: %s", id)
	}
	return order, nil
}

func (r *InMemoryOrderRepository) Save(order *Order) error {
	r.orders[order.ID] = order
	return nil
}

func (r *InMemoryOrderRepository) FindByCustomerID(customerID string) ([]*Order, error) {
	var customerOrders []*Order
	for _, order := range r.orders {
		if order.CustomerID == customerID {
			customerOrders = append(customerOrders, order)
		}
	}
	return customerOrders, nil
}

func main() {
	fmt.Println("🏛️ Domain-Driven Design Demo")
	fmt.Println("============================")

	// Setup repositories
	productRepo := NewInMemoryProductRepository()
	orderRepo := NewInMemoryOrderRepository()
	orderService := NewOrderService(productRepo)

	// Create sample products
	laptop := NewProduct("P001", "Gaming Laptop", NewMoney(1299.99, "USD"), 5)
	mouse := NewProduct("P002", "Wireless Mouse", NewMoney(29.99, "USD"), 20)

	productRepo.Save(laptop)
	productRepo.Save(mouse)

	// Create customer
	customer := NewCustomer("C001", "John Doe", "john@example.com")

	fmt.Printf("\n📦 Products Available:\n")
	fmt.Printf("   %s: $%.2f (Stock: %d)\n", laptop.Name, laptop.Price.Amount, laptop.Stock)
	fmt.Printf("   %s: $%.2f (Stock: %d)\n", mouse.Name, mouse.Price.Amount, mouse.Stock)

	// Create and process order
	fmt.Printf("\n🛒 Creating Order for %s:\n", customer.Name)
	order := NewOrder("O001", customer.ID)

	// Add items to order
	fmt.Println("   Adding Gaming Laptop (qty: 1)")
	order.AddItem(laptop.ID, 1, laptop.Price)

	fmt.Println("   Adding Wireless Mouse (qty: 2)")
	order.AddItem(mouse.ID, 2, mouse.Price)

	fmt.Printf("   Order Total: $%.2f\n", order.Total.Amount)

	// Process the order
	fmt.Println("\n⚙️ Processing Order:")
	if err := orderService.ProcessOrder(order); err != nil {
		fmt.Printf("   ❌ Order processing failed: %v\n", err)
		return
	}

	fmt.Printf("   ✅ Order confirmed with status: %s\n", order.Status)

	// Save order
	orderRepo.Save(order)

	// Check updated inventory
	fmt.Printf("\n📊 Updated Inventory:\n")
	updatedLaptop, _ := productRepo.FindByID(laptop.ID)
	updatedMouse, _ := productRepo.FindByID(mouse.ID)
	fmt.Printf("   %s: Stock remaining: %d\n", updatedLaptop.Name, updatedLaptop.Stock)
	fmt.Printf("   %s: Stock remaining: %d\n", updatedMouse.Name, updatedMouse.Stock)

	// Demonstrate business rules
	fmt.Printf("\n🔒 Testing Business Rules:\n")

	// Try to add item to confirmed order
	fmt.Println("   Attempting to add item to confirmed order...")
	if err := order.AddItem("P003", 1, NewMoney(50, "USD")); err != nil {
		fmt.Printf("   ✅ Correctly prevented: %v\n", err)
	}

	// Try to order more than available stock
	fmt.Println("   Attempting to order more laptops than in stock...")
	newOrder := NewOrder("O002", customer.ID)
	newOrder.AddItem(laptop.ID, 10, laptop.Price) // More than available stock
	if err := orderService.ProcessOrder(newOrder); err != nil {
		fmt.Printf("   ✅ Correctly prevented: %v\n", err)
	}

	fmt.Println("\n✅ Domain-Driven Design Demo completed!")
	fmt.Println("\nKey DDD Concepts Demonstrated:")
	fmt.Println("   • Value Objects: Money, Address (immutable)")
	fmt.Println("   • Entities: Customer, Product (with identity)")
	fmt.Println("   • Aggregate: Order (consistency boundary)")
	fmt.Println("   • Domain Service: OrderService (business logic)")
	fmt.Println("   • Repository: Data access abstraction")
	fmt.Println("   • Business Rules: Enforced within domain model")
}