package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// SagaState represents the current state of a saga execution
type SagaState struct {
	SagaID          string                 `json:"saga_id"`
	Status          string                 `json:"status"` // RUNNING, COMPLETED, COMPENSATING, FAILED
	CurrentStep     int                    `json:"current_step"`
	CompletedSteps  []string               `json:"completed_steps"`
	FailedStep      string                 `json:"failed_step,omitempty"`
	StartTime       time.Time              `json:"start_time"`
	EndTime         *time.Time             `json:"end_time,omitempty"`
	CompensatedSteps []string              `json:"compensated_steps"`
	Data            map[string]interface{} `json:"data"`
}

// SagaLogEntry represents a single log entry
type SagaLogEntry struct {
	SagaID    string                 `json:"saga_id"`
	Timestamp time.Time              `json:"timestamp"`
	Event     string                 `json:"event"`
	Step      string                 `json:"step,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Error     string                 `json:"error,omitempty"`
}

// SagaLogger provides logging and state management for sagas
type SagaLogger struct {
	states map[string]*SagaState
	logs   []SagaLogEntry
	mu     sync.RWMutex
}

func NewSagaLogger() *SagaLogger {
	return &SagaLogger{
		states: make(map[string]*SagaState),
		logs:   make([]SagaLogEntry, 0),
	}
}

func (sl *SagaLogger) StartSaga(sagaID string, data map[string]interface{}) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	
	state := &SagaState{
		SagaID:         sagaID,
		Status:         "RUNNING",
		CurrentStep:    0,
		CompletedSteps: make([]string, 0),
		StartTime:      time.Now(),
		Data:           data,
	}
	
	sl.states[sagaID] = state
	
	entry := SagaLogEntry{
		SagaID:    sagaID,
		Timestamp: time.Now(),
		Event:     "SAGA_STARTED",
		Data:      data,
	}
	
	sl.logs = append(sl.logs, entry)
	fmt.Printf("[SagaLogger] Saga started: %s\n", sagaID)
}

func (sl *SagaLogger) LogStepStarted(sagaID, stepName string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	
	if state, exists := sl.states[sagaID]; exists {
		state.CurrentStep++
	}
	
	entry := SagaLogEntry{
		SagaID:    sagaID,
		Timestamp: time.Now(),
		Event:     "STEP_STARTED",
		Step:      stepName,
	}
	
	sl.logs = append(sl.logs, entry)
	fmt.Printf("[SagaLogger] Step started: %s - %s\n", sagaID, stepName)
}

func (sl *SagaLogger) LogStepCompleted(sagaID, stepName string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	
	if state, exists := sl.states[sagaID]; exists {
		state.CompletedSteps = append(state.CompletedSteps, stepName)
	}
	
	entry := SagaLogEntry{
		SagaID:    sagaID,
		Timestamp: time.Now(),
		Event:     "STEP_COMPLETED",
		Step:      stepName,
	}
	
	sl.logs = append(sl.logs, entry)
	fmt.Printf("[SagaLogger] Step completed: %s - %s\n", sagaID, stepName)
}

func (sl *SagaLogger) LogStepFailed(sagaID, stepName string, err error) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	
	if state, exists := sl.states[sagaID]; exists {
		state.Status = "COMPENSATING"
		state.FailedStep = stepName
	}
	
	entry := SagaLogEntry{
		SagaID:    sagaID,
		Timestamp: time.Now(),
		Event:     "STEP_FAILED",
		Step:      stepName,
		Error:     err.Error(),
	}
	
	sl.logs = append(sl.logs, entry)
	fmt.Printf("[SagaLogger] Step failed: %s - %s: %v\n", sagaID, stepName, err)
}

func (sl *SagaLogger) LogCompensationStarted(sagaID string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	
	if state, exists := sl.states[sagaID]; exists {
		state.Status = "COMPENSATING"
		state.CompensatedSteps = make([]string, 0)
	}
	
	entry := SagaLogEntry{
		SagaID:    sagaID,
		Timestamp: time.Now(),
		Event:     "COMPENSATION_STARTED",
	}
	
	sl.logs = append(sl.logs, entry)
	fmt.Printf("[SagaLogger] Compensation started: %s\n", sagaID)
}

func (sl *SagaLogger) LogCompensationCompleted(sagaID, stepName string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	
	if state, exists := sl.states[sagaID]; exists {
		state.CompensatedSteps = append(state.CompensatedSteps, stepName)
	}
	
	entry := SagaLogEntry{
		SagaID:    sagaID,
		Timestamp: time.Now(),
		Event:     "COMPENSATION_COMPLETED",
		Step:      stepName,
	}
	
	sl.logs = append(sl.logs, entry)
	fmt.Printf("[SagaLogger] Compensation completed: %s - %s\n", sagaID, stepName)
}

func (sl *SagaLogger) LogSagaCompleted(sagaID string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	
	if state, exists := sl.states[sagaID]; exists {
		state.Status = "COMPLETED"
		now := time.Now()
		state.EndTime = &now
	}
	
	entry := SagaLogEntry{
		SagaID:    sagaID,
		Timestamp: time.Now(),
		Event:     "SAGA_COMPLETED",
	}
	
	sl.logs = append(sl.logs, entry)
	fmt.Printf("[SagaLogger] Saga completed: %s\n", sagaID)
}

func (sl *SagaLogger) LogSagaFailed(sagaID string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	
	if state, exists := sl.states[sagaID]; exists {
		state.Status = "FAILED"
		now := time.Now()
		state.EndTime = &now
	}
	
	entry := SagaLogEntry{
		SagaID:    sagaID,
		Timestamp: time.Now(),
		Event:     "SAGA_FAILED",
	}
	
	sl.logs = append(sl.logs, entry)
	fmt.Printf("[SagaLogger] Saga failed: %s\n", sagaID)
}

func (sl *SagaLogger) GetSagaState(sagaID string) (*SagaState, bool) {
	sl.mu.RLock()
	defer sl.mu.RUnlock()
	
	state, exists := sl.states[sagaID]
	return state, exists
}

func (sl *SagaLogger) GetSagaLogs(sagaID string) []SagaLogEntry {
	sl.mu.RLock()
	defer sl.mu.RUnlock()
	
	var sagaLogs []SagaLogEntry
	for _, log := range sl.logs {
		if log.SagaID == sagaID {
			sagaLogs = append(sagaLogs, log)
		}
	}
	
	return sagaLogs
}

func (sl *SagaLogger) PrintSagaReport(sagaID string) {
	sl.mu.RLock()
	defer sl.mu.RUnlock()
	
	state, exists := sl.states[sagaID]
	if !exists {
		fmt.Printf("Saga %s not found\n", sagaID)
		return
	}
	
	fmt.Printf("\n=== Saga Report: %s ===\n", sagaID)
	fmt.Printf("Status: %s\n", state.Status)
	fmt.Printf("Start Time: %s\n", state.StartTime.Format(time.RFC3339))
	
	if state.EndTime != nil {
		duration := state.EndTime.Sub(state.StartTime)
		fmt.Printf("End Time: %s\n", state.EndTime.Format(time.RFC3339))
		fmt.Printf("Duration: %s\n", duration)
	}
	
	fmt.Printf("Completed Steps: %v\n", state.CompletedSteps)
	
	if state.FailedStep != "" {
		fmt.Printf("Failed Step: %s\n", state.FailedStep)
	}
	
	if len(state.CompensatedSteps) > 0 {
		fmt.Printf("Compensated Steps: %v\n", state.CompensatedSteps)
	}
	
	// Print detailed logs
	fmt.Println("\nDetailed Logs:")
	for _, log := range sl.logs {
		if log.SagaID == sagaID {
			logJSON, _ := json.MarshalIndent(log, "", "  ")
			fmt.Println(string(logJSON))
		}
	}
	fmt.Println("=== End Report ===\n")
}

func (sl *SagaLogger) GetAllSagas() map[string]*SagaState {
	sl.mu.RLock()
	defer sl.mu.RUnlock()
	
	// Return a copy to avoid race conditions
	result := make(map[string]*SagaState)
	for k, v := range sl.states {
		result[k] = v
	}
	
	return result
}