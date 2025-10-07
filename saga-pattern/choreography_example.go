package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Event represents a domain event in choreography-based saga
type Event struct {
	Type      string
	OrderID   string
	Data      interface{}
	Timestamp time.Time
}

// EventBus simulates an event bus for choreography
type EventBus struct {
	subscribers map[string][]chan Event
	mu          sync.RWMutex
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string][]chan Event),
	}
}

func (eb *EventBus) Subscribe(eventType string, ch chan Event) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.subscribers[eventType] = append(eb.subscribers[eventType], ch)
}

func (eb *EventBus) Publish(event Event) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	
	if subscribers, exists := eb.subscribers[event.Type]; exists {
		for _, ch := range subscribers {
			select {
			case ch <- event:
			default:
				// Channel is full, skip
			}
		}
	}
}

// Services in choreography-based saga
type OrderService struct {
	eventBus *EventBus
	events   chan Event
}

type PaymentService struct {
	eventBus *EventBus
	events   chan Event
}

type InventoryService struct {
	eventBus *EventBus
	events   chan Event
}

type ShippingService struct {
	eventBus *EventBus
	events   chan Event
}

func NewOrderService(eventBus *EventBus) *OrderService {
	os := &OrderService{
		eventBus: eventBus,
		events:   make(chan Event, 10),
	}
	
	// Subscribe to relevant events
	eventBus.Subscribe("PaymentProcessed", os.events)
	eventBus.Subscribe("PaymentFailed", os.events)
	eventBus.Subscribe("InventoryReserved", os.events)
	eventBus.Subscribe("InventoryFailed", os.events)
	eventBus.Subscribe("ShipmentCreated", os.events)
	eventBus.Subscribe("ShipmentFailed", os.events)
	
	return os
}

func (os *OrderService) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case event := <-os.events:
				os.handleEvent(event)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (os *OrderService) CreateOrder(orderID string) {
	fmt.Printf("[OrderService] Creating order: %s\n", orderID)
	
	// Publish order created event
	event := Event{
		Type:      "OrderCreated",
		OrderID:   orderID,
		Data:      map[string]interface{}{"total": 100.0},
		Timestamp: time.Now(),
	}
	os.eventBus.Publish(event)
}

func (os *OrderService) handleEvent(event Event) {
	switch event.Type {
	case "PaymentProcessed":
		fmt.Printf("[OrderService] Payment processed for order: %s\n", event.OrderID)
	case "PaymentFailed":
		fmt.Printf("[OrderService] Payment failed, cancelling order: %s\n", event.OrderID)
		os.cancelOrder(event.OrderID)
	case "InventoryReserved":
		fmt.Printf("[OrderService] Inventory reserved for order: %s\n", event.OrderID)
	case "InventoryFailed":
		fmt.Printf("[OrderService] Inventory failed, cancelling order: %s\n", event.OrderID)
		os.cancelOrder(event.OrderID)
	case "ShipmentCreated":
		fmt.Printf("[OrderService] Order completed successfully: %s\n", event.OrderID)
	case "ShipmentFailed":
		fmt.Printf("[OrderService] Shipping failed, cancelling order: %s\n", event.OrderID)
		os.cancelOrder(event.OrderID)
	}
}

func (os *OrderService) cancelOrder(orderID string) {
	fmt.Printf("[OrderService] Cancelling order: %s\n", orderID)
	event := Event{
		Type:      "OrderCancelled",
		OrderID:   orderID,
		Timestamp: time.Now(),
	}
	os.eventBus.Publish(event)
}

func NewPaymentService(eventBus *EventBus) *PaymentService {
	ps := &PaymentService{
		eventBus: eventBus,
		events:   make(chan Event, 10),
	}
	
	eventBus.Subscribe("OrderCreated", ps.events)
	eventBus.Subscribe("OrderCancelled", ps.events)
	
	return ps
}

func (ps *PaymentService) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case event := <-ps.events:
				ps.handleEvent(event)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (ps *PaymentService) handleEvent(event Event) {
	switch event.Type {
	case "OrderCreated":
		ps.processPayment(event.OrderID, event.Data)
	case "OrderCancelled":
		ps.refundPayment(event.OrderID)
	}
}

func (ps *PaymentService) processPayment(orderID string, data interface{}) {
	fmt.Printf("[PaymentService] Processing payment for order: %s\n", orderID)
	
	// Simulate payment processing
	time.Sleep(100 * time.Millisecond)
	
	// Simulate success/failure
	success := true // Change to false to simulate failure
	
	var eventType string
	if success {
		eventType = "PaymentProcessed"
		fmt.Printf("[PaymentService] Payment successful for order: %s\n", orderID)
	} else {
		eventType = "PaymentFailed"
		fmt.Printf("[PaymentService] Payment failed for order: %s\n", orderID)
	}
	
	event := Event{
		Type:      eventType,
		OrderID:   orderID,
		Timestamp: time.Now(),
	}
	ps.eventBus.Publish(event)
}

func (ps *PaymentService) refundPayment(orderID string) {
	fmt.Printf("[PaymentService] Refunding payment for order: %s\n", orderID)
}

func NewInventoryService(eventBus *EventBus) *InventoryService {
	is := &InventoryService{
		eventBus: eventBus,
		events:   make(chan Event, 10),
	}
	
	eventBus.Subscribe("PaymentProcessed", is.events)
	eventBus.Subscribe("OrderCancelled", is.events)
	
	return is
}

func (is *InventoryService) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case event := <-is.events:
				is.handleEvent(event)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (is *InventoryService) handleEvent(event Event) {
	switch event.Type {
	case "PaymentProcessed":
		is.reserveInventory(event.OrderID)
	case "OrderCancelled":
		is.releaseInventory(event.OrderID)
	}
}

func (is *InventoryService) reserveInventory(orderID string) {
	fmt.Printf("[InventoryService] Reserving inventory for order: %s\n", orderID)
	
	time.Sleep(100 * time.Millisecond)
	
	success := true // Change to false to simulate failure
	
	var eventType string
	if success {
		eventType = "InventoryReserved"
		fmt.Printf("[InventoryService] Inventory reserved for order: %s\n", orderID)
	} else {
		eventType = "InventoryFailed"
		fmt.Printf("[InventoryService] Inventory reservation failed for order: %s\n", orderID)
	}
	
	event := Event{
		Type:      eventType,
		OrderID:   orderID,
		Timestamp: time.Now(),
	}
	is.eventBus.Publish(event)
}

func (is *InventoryService) releaseInventory(orderID string) {
	fmt.Printf("[InventoryService] Releasing inventory for order: %s\n", orderID)
}

func NewShippingService(eventBus *EventBus) *ShippingService {
	ss := &ShippingService{
		eventBus: eventBus,
		events:   make(chan Event, 10),
	}
	
	eventBus.Subscribe("InventoryReserved", ss.events)
	eventBus.Subscribe("OrderCancelled", ss.events)
	
	return ss
}

func (ss *ShippingService) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case event := <-ss.events:
				ss.handleEvent(event)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (ss *ShippingService) handleEvent(event Event) {
	switch event.Type {
	case "InventoryReserved":
		ss.createShipment(event.OrderID)
	case "OrderCancelled":
		ss.cancelShipment(event.OrderID)
	}
}

func (ss *ShippingService) createShipment(orderID string) {
	fmt.Printf("[ShippingService] Creating shipment for order: %s\n", orderID)
	
	time.Sleep(100 * time.Millisecond)
	
	success := true // Change to false to simulate failure
	
	var eventType string
	if success {
		eventType = "ShipmentCreated"
		fmt.Printf("[ShippingService] Shipment created for order: %s\n", orderID)
	} else {
		eventType = "ShipmentFailed"
		fmt.Printf("[ShippingService] Shipment creation failed for order: %s\n", orderID)
	}
	
	event := Event{
		Type:      eventType,
		OrderID:   orderID,
		Timestamp: time.Now(),
	}
	ss.eventBus.Publish(event)
}

func (ss *ShippingService) cancelShipment(orderID string) {
	fmt.Printf("[ShippingService] Cancelling shipment for order: %s\n", orderID)
}

func runChoreographyExample() {
	fmt.Println("=== Choreography-Based Saga Example ===")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	// Create event bus
	eventBus := NewEventBus()
	
	// Create services
	orderService := NewOrderService(eventBus)
	paymentService := NewPaymentService(eventBus)
	inventoryService := NewInventoryService(eventBus)
	shippingService := NewShippingService(eventBus)
	
	// Start services
	orderService.Start(ctx)
	paymentService.Start(ctx)
	inventoryService.Start(ctx)
	shippingService.Start(ctx)
	
	// Give services time to start
	time.Sleep(100 * time.Millisecond)
	
	// Trigger saga by creating an order
	orderService.CreateOrder("order_choreography_123")
	
	// Wait for saga to complete
	time.Sleep(2 * time.Second)
}