package main

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// Event represents a domain event
type Event struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Source    string                 `json:"source"`
	Data      map[string]interface{} `json:"data"`
}

// EventBus handles event publishing and subscription
type EventBus struct {
	subscribers map[string][]chan Event
	mu          sync.RWMutex
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string][]chan Event),
	}
}

func (eb *EventBus) Subscribe(eventType string) <-chan Event {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	
	ch := make(chan Event, 10)
	eb.subscribers[eventType] = append(eb.subscribers[eventType], ch)
	return ch
}

func (eb *EventBus) Publish(event Event) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	
	if subscribers, exists := eb.subscribers[event.Type]; exists {
		for _, ch := range subscribers {
			select {
			case ch <- event:
			default:
				log.Printf("Channel full, dropping event: %s", event.ID)
			}
		}
	}
}

// Services
type OrderService struct {
	eventBus *EventBus
}

func (os *OrderService) CreateOrder(customerID, productID string, amount float64) {
	orderID := fmt.Sprintf("order-%d", time.Now().Unix())
	
	event := Event{
		ID:        fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		Type:      "OrderCreated",
		Timestamp: time.Now(),
		Source:    "order-service",
		Data: map[string]interface{}{
			"orderId":    orderID,
			"customerId": customerID,
			"productId":  productID,
			"amount":     amount,
		},
	}
	
	fmt.Printf("📦 Order created: %s\n", orderID)
	os.eventBus.Publish(event)
}

type InventoryService struct {
	eventBus *EventBus
}

func (is *InventoryService) Start() {
	orderEvents := is.eventBus.Subscribe("OrderCreated")
	
	go func() {
		for event := range orderEvents {
			is.handleOrderCreated(event)
		}
	}()
}

func (is *InventoryService) handleOrderCreated(event Event) {
	productID := event.Data["productId"].(string)
	fmt.Printf("📋 Inventory: Checking stock for product %s\n", productID)
	
	// Simulate inventory check
	time.Sleep(100 * time.Millisecond)
	
	reservationEvent := Event{
		ID:        fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		Type:      "InventoryReserved",
		Timestamp: time.Now(),
		Source:    "inventory-service",
		Data: map[string]interface{}{
			"orderId":   event.Data["orderId"],
			"productId": productID,
			"reserved":  true,
		},
	}
	
	is.eventBus.Publish(reservationEvent)
}

type PaymentService struct {
	eventBus *EventBus
}

func (ps *PaymentService) Start() {
	inventoryEvents := ps.eventBus.Subscribe("InventoryReserved")
	
	go func() {
		for event := range inventoryEvents {
			ps.handleInventoryReserved(event)
		}
	}()
}

func (ps *PaymentService) handleInventoryReserved(event Event) {
	orderID := event.Data["orderId"].(string)
	fmt.Printf("💳 Payment: Processing payment for order %s\n", orderID)
	
	// Simulate payment processing
	time.Sleep(200 * time.Millisecond)
	
	paymentEvent := Event{
		ID:        fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		Type:      "PaymentProcessed",
		Timestamp: time.Now(),
		Source:    "payment-service",
		Data: map[string]interface{}{
			"orderId": orderID,
			"status":  "completed",
		},
	}
	
	ps.eventBus.Publish(paymentEvent)
}

type NotificationService struct {
	eventBus *EventBus
}

func (ns *NotificationService) Start() {
	paymentEvents := ns.eventBus.Subscribe("PaymentProcessed")
	
	go func() {
		for event := range paymentEvents {
			ns.handlePaymentProcessed(event)
		}
	}()
}

func (ns *NotificationService) handlePaymentProcessed(event Event) {
	orderID := event.Data["orderId"].(string)
	fmt.Printf("📧 Notification: Sending confirmation for order %s\n", orderID)
	
	confirmationEvent := Event{
		ID:        fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		Type:      "CustomerNotified",
		Timestamp: time.Now(),
		Source:    "notification-service",
		Data: map[string]interface{}{
			"orderId": orderID,
			"sent":    true,
		},
	}
	
	ns.eventBus.Publish(confirmationEvent)
}

func main() {
	fmt.Println("🚀 Event-Driven Architecture Demo")
	fmt.Println("==================================")
	
	// Initialize event bus
	eventBus := NewEventBus()
	
	// Initialize services
	orderService := &OrderService{eventBus: eventBus}
	inventoryService := &InventoryService{eventBus: eventBus}
	paymentService := &PaymentService{eventBus: eventBus}
	notificationService := &NotificationService{eventBus: eventBus}
	
	// Start services (consumers)
	inventoryService.Start()
	paymentService.Start()
	notificationService.Start()
	
	// Give services time to start
	time.Sleep(100 * time.Millisecond)
	
	// Create some orders (producers)
	fmt.Println("\n📝 Creating orders...")
	orderService.CreateOrder("customer-123", "product-456", 99.99)
	orderService.CreateOrder("customer-789", "product-101", 149.50)
	
	// Wait for event processing
	time.Sleep(2 * time.Second)
	
	fmt.Println("\n✅ Event processing completed!")
	fmt.Println("\n🔍 Key Benefits Demonstrated:")
	fmt.Println("• Loose coupling: Services don't directly call each other")
	fmt.Println("• Asynchronous processing: Events processed independently")
	fmt.Println("• Scalability: Each service can be scaled separately")
	fmt.Println("• Resilience: Service failures don't cascade")
}