package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

// Enhanced saga orchestrator with logging
type EnhancedSagaOrchestrator struct {
	steps  []SagaStep
	logger *SagaLogger
}

func NewEnhancedSagaOrchestrator(steps []SagaStep) *EnhancedSagaOrchestrator {
	return &EnhancedSagaOrchestrator{
		steps:  steps,
		logger: NewSagaLogger(),
	}
}

func (eso *EnhancedSagaOrchestrator) Execute(ctx context.Context, sagaID string, order *Order) error {
	// Start saga logging
	sagaData := map[string]interface{}{
		"order_id": order.ID,
		"user_id":  order.UserID,
		"total":    order.Total,
	}
	eso.logger.StartSaga(sagaID, sagaData)

	completedSteps := 0

	for i, step := range eso.steps {
		eso.logger.LogStepStarted(sagaID, step.Name)
		
		if err := step.Execute(ctx, order); err != nil {
			eso.logger.LogStepFailed(sagaID, step.Name, err)
			eso.logger.LogCompensationStarted(sagaID)
			
			// Execute compensations in reverse order
			compensationErr := eso.compensate(ctx, sagaID, completedSteps-1, order)
			eso.logger.LogSagaFailed(sagaID)
			
			if compensationErr != nil {
				return fmt.Errorf("saga failed and compensation failed: %v, compensation error: %v", err, compensationErr)
			}
			return fmt.Errorf("saga failed but compensated successfully: %v", err)
		}
		
		eso.logger.LogStepCompleted(sagaID, step.Name)
		completedSteps = i + 1
		time.Sleep(100 * time.Millisecond) // Simulate processing time
	}

	eso.logger.LogSagaCompleted(sagaID)
	return nil
}

func (eso *EnhancedSagaOrchestrator) compensate(ctx context.Context, sagaID string, lastCompletedStep int, order *Order) error {
	for i := lastCompletedStep; i >= 0; i-- {
		step := eso.steps[i]
		
		if err := step.Compensate(ctx, order); err != nil {
			// Log compensation failure but continue with other compensations
			fmt.Printf("Compensation failed for step %s: %v\n", step.Name, err)
		} else {
			eso.logger.LogCompensationCompleted(sagaID, step.Name)
		}
		time.Sleep(50 * time.Millisecond)
	}
	
	return nil
}

func (eso *EnhancedSagaOrchestrator) GetSagaState(sagaID string) (*SagaState, bool) {
	return eso.logger.GetSagaState(sagaID)
}

func (eso *EnhancedSagaOrchestrator) PrintSagaReport(sagaID string) {
	eso.logger.PrintSagaReport(sagaID)
}

func runEnhancedExample() {
	fmt.Println("=== Enhanced Saga with Logging ===")
	
	ctx := context.Background()

	// Create enhanced saga orchestrator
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

	orchestrator := NewEnhancedSagaOrchestrator(steps)

	// Create sample order
	order := &Order{
		ID:     "order_enhanced_123",
		UserID: "user_456",
		Items: []OrderItem{
			{ProductID: "prod_1", Quantity: 2, Price: 25.99},
			{ProductID: "prod_2", Quantity: 1, Price: 15.50},
		},
		Total:  67.48,
		Status: "PENDING",
	}

	sagaID := "saga_" + order.ID

	// Execute saga
	if err := orchestrator.Execute(ctx, sagaID, order); err != nil {
		log.Printf("Saga execution result: %v", err)
	}

	// Print detailed report
	orchestrator.PrintSagaReport(sagaID)

	// Demonstrate saga state querying
	if state, exists := orchestrator.GetSagaState(sagaID); exists {
		fmt.Printf("Final saga status: %s\n", state.Status)
		fmt.Printf("Completed steps: %d\n", len(state.CompletedSteps))
	}
}

func runFailureScenario() {
	fmt.Println("\n=== Failure Scenario with Enhanced Logging ===")
	
	ctx := context.Background()

	// Create saga with failing step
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
				return fmt.Errorf("shipping service temporarily unavailable")
			},
			Compensate: cancelShipment,
		},
	}

	orchestrator := NewEnhancedSagaOrchestrator(steps)

	// Create sample order
	order := &Order{
		ID:     "order_failure_456",
		UserID: "user_789",
		Items: []OrderItem{
			{ProductID: "prod_3", Quantity: 1, Price: 99.99},
		},
		Total:  99.99,
		Status: "PENDING",
	}

	sagaID := "saga_" + order.ID

	// Execute saga (will fail)
	if err := orchestrator.Execute(ctx, sagaID, order); err != nil {
		log.Printf("Saga execution result: %v", err)
	}

	// Print detailed report
	orchestrator.PrintSagaReport(sagaID)
}

func demonstrateAllExamples() {
	// Run orchestration example
	runEnhancedExample()
	
	// Run failure scenario
	runFailureScenario()
	
	// Run choreography example
	runChoreographyExample()
}