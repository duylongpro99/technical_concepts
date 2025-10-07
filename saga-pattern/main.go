package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

// Order represents an e-commerce order
type Order struct {
	ID       string
	UserID   string
	Items    []OrderItem
	Total    float64
	Status   string
	PaymentID string
	ShipmentID string
}

type OrderItem struct {
	ProductID string
	Quantity  int
	Price     float64
}

// SagaStep represents a single step in the saga
type SagaStep struct {
	Name       string
	Execute    func(ctx context.Context, order *Order) error
	Compensate func(ctx context.Context, order *Order) error
}

// SagaOrchestrator manages the saga execution
type SagaOrchestrator struct {
	steps []SagaStep
}

// OrderSaga demonstrates saga pattern for order processing
type OrderSaga struct {
	orchestrator *SagaOrchestrator
}

func NewOrderSaga() *OrderSaga {
	steps := []SagaStep{
		{
			Name:       "CreateOrder",
			Execute:    createOrder,
			Compensate: cancelOrder,
		},
		{
			Name:       "ProcessPayment",
			Execute:    processPayment,
			Compensate: refundPayment,
		},
		{
			Name:       "ReserveInventory",
			Execute:    reserveInventory,
			Compensate: releaseInventory,
		},
		{
			Name:       "CreateShipment",
			Execute:    createShipment,
			Compensate: cancelShipment,
		},
	}

	return &OrderSaga{
		orchestrator: &SagaOrchestrator{steps: steps},
	}
}

// Execute runs the saga with compensation on failure
func (o *SagaOrchestrator) Execute(ctx context.Context, order *Order) error {
	completedSteps := 0

	for i, step := range o.steps {
		fmt.Printf("Executing step: %s\n", step.Name)
		
		if err := step.Execute(ctx, order); err != nil {
			fmt.Printf("Step %s failed: %v\n", step.Name, err)
			fmt.Println("Starting compensation...")
			
			// Execute compensations in reverse order
			return o.compensate(ctx, completedSteps-1, order)
		}
		
		completedSteps = i + 1
		fmt.Printf("Step %s completed successfully\n", step.Name)
		time.Sleep(100 * time.Millisecond) // Simulate processing time
	}

	fmt.Println("Saga completed successfully!")
	return nil
}

func (o *SagaOrchestrator) compensate(ctx context.Context, lastCompletedStep int, order *Order) error {
	for i := lastCompletedStep; i >= 0; i-- {
		step := o.steps[i]
		fmt.Printf("Compensating step: %s\n", step.Name)
		
		if err := step.Compensate(ctx, order); err != nil {
			fmt.Printf("Compensation failed for step %s: %v\n", step.Name, err)
			// In real implementation, you might want to retry or alert
		} else {
			fmt.Printf("Step %s compensated successfully\n", step.Name)
		}
		time.Sleep(50 * time.Millisecond)
	}
	
	fmt.Println("Compensation completed")
	return fmt.Errorf("saga failed and compensated")
}

// Step implementations
func createOrder(ctx context.Context, order *Order) error {
	order.Status = "CREATED"
	fmt.Printf("Order %s created for user %s\n", order.ID, order.UserID)
	return nil
}

func cancelOrder(ctx context.Context, order *Order) error {
	order.Status = "CANCELLED"
	fmt.Printf("Order %s cancelled\n", order.ID)
	return nil
}

func processPayment(ctx context.Context, order *Order) error {
	// Simulate payment processing
	order.PaymentID = fmt.Sprintf("pay_%s", order.ID)
	fmt.Printf("Payment processed: %s for amount $%.2f\n", order.PaymentID, order.Total)
	return nil
}

func refundPayment(ctx context.Context, order *Order) error {
	if order.PaymentID != "" {
		fmt.Printf("Payment refunded: %s for amount $%.2f\n", order.PaymentID, order.Total)
		order.PaymentID = ""
	}
	return nil
}

func reserveInventory(ctx context.Context, order *Order) error {
	for _, item := range order.Items {
		fmt.Printf("Reserved %d units of product %s\n", item.Quantity, item.ProductID)
	}
	return nil
}

func releaseInventory(ctx context.Context, order *Order) error {
	for _, item := range order.Items {
		fmt.Printf("Released %d units of product %s\n", item.Quantity, item.ProductID)
	}
	return nil
}

func createShipment(ctx context.Context, order *Order) error {
	order.ShipmentID = fmt.Sprintf("ship_%s", order.ID)
	fmt.Printf("Shipment created: %s\n", order.ShipmentID)
	return nil
}

func cancelShipment(ctx context.Context, order *Order) error {
	if order.ShipmentID != "" {
		fmt.Printf("Shipment cancelled: %s\n", order.ShipmentID)
		order.ShipmentID = ""
	}
	return nil
}

// Simulate failure scenarios
func createFailingOrderSaga() *OrderSaga {
	steps := []SagaStep{
		{
			Name:       "CreateOrder",
			Execute:    createOrder,
			Compensate: cancelOrder,
		},
		{
			Name:       "ProcessPayment",
			Execute:    processPayment,
			Compensate: refundPayment,
		},
		{
			Name:       "ReserveInventory",
			Execute:    reserveInventory,
			Compensate: releaseInventory,
		},
		{
			Name: "CreateShipment",
			Execute: func(ctx context.Context, order *Order) error {
				return fmt.Errorf("shipping service unavailable")
			},
			Compensate: cancelShipment,
		},
	}

	return &OrderSaga{
		orchestrator: &SagaOrchestrator{steps: steps},
	}
}

func main() {
	ctx := context.Background()

	// Create sample order
	order := &Order{
		ID:     "order_123",
		UserID: "user_456",
		Items: []OrderItem{
			{ProductID: "prod_1", Quantity: 2, Price: 25.99},
			{ProductID: "prod_2", Quantity: 1, Price: 15.50},
		},
		Total:  67.48,
		Status: "PENDING",
	}

	fmt.Println("=== Basic Orchestration Example ===")
	fmt.Println("\n1. Successful Saga Execution")
	successSaga := NewOrderSaga()
	if err := successSaga.orchestrator.Execute(ctx, order); err != nil {
		log.Printf("Saga failed: %v", err)
	}

	fmt.Println("\n2. Failed Saga with Compensation")
	// Reset order state
	order.Status = "PENDING"
	order.PaymentID = ""
	order.ShipmentID = ""

	failingSaga := createFailingOrderSaga()
	if err := failingSaga.orchestrator.Execute(ctx, order); err != nil {
		log.Printf("Saga failed: %v", err)
	}

	fmt.Printf("\nFinal order status: %s\n", order.Status)

	// Run enhanced examples
	runEnhancedExample()
	runFailureScenario()
	
	// Run choreography example
	runChoreographyExample()
}