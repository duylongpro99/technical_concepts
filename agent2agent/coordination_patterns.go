package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// CoordinationPattern defines different agent coordination strategies
type CoordinationPattern interface {
	Execute(ctx context.Context, agents []Agent, task interface{}) error
}

// PipelineCoordination implements pipeline processing pattern
type PipelineCoordination struct {
	broker *MessageBroker
}

func NewPipelineCoordination(broker *MessageBroker) *PipelineCoordination {
	return &PipelineCoordination{broker: broker}
}

func (pc *PipelineCoordination) Execute(ctx context.Context, agents []Agent, task interface{}) error {
	data := task.(map[string]interface{})
	
	fmt.Printf("[Pipeline] Starting pipeline with %d agents\n", len(agents))
	
	currentData := data
	for i, agent := range agents {
		msg := Message{
			From:           "coordinator",
			To:             agent.ID(),
			Type:           "pipeline_step",
			Content:        currentData,
			ConversationID: generateConversationID(),
			Timestamp:      time.Now(),
		}
		
		if err := pc.broker.SendMessage(msg); err != nil {
			return fmt.Errorf("failed to send message to agent %s: %v", agent.ID(), err)
		}
		
		fmt.Printf("[Pipeline] Step %d: Sent data to %s\n", i+1, agent.ID())
		time.Sleep(200 * time.Millisecond) // Wait for processing
	}
	
	return nil
}

// ParallelCoordination implements parallel processing pattern
type ParallelCoordination struct {
	broker *MessageBroker
}

func NewParallelCoordination(broker *MessageBroker) *ParallelCoordination {
	return &ParallelCoordination{broker: broker}
}

func (pc *ParallelCoordination) Execute(ctx context.Context, agents []Agent, task interface{}) error {
	data := task.(map[string]interface{})
	
	fmt.Printf("[Parallel] Starting parallel processing with %d agents\n", len(agents))
	
	var wg sync.WaitGroup
	for _, agent := range agents {
		wg.Add(1)
		go func(a Agent) {
			defer wg.Done()
			
			msg := Message{
				From:           "coordinator",
				To:             a.ID(),
				Type:           "parallel_task",
				Content:        data,
				ConversationID: generateConversationID(),
				Timestamp:      time.Now(),
			}
			
			if err := pc.broker.SendMessage(msg); err != nil {
				fmt.Printf("[Parallel] Failed to send message to %s: %v\n", a.ID(), err)
			} else {
				fmt.Printf("[Parallel] Sent task to %s\n", a.ID())
			}
		}(agent)
	}
	
	wg.Wait()
	fmt.Println("[Parallel] All tasks dispatched")
	return nil
}

// HierarchicalCoordination implements hierarchical coordination pattern
type HierarchicalCoordination struct {
	broker    *MessageBroker
	hierarchy map[string][]string // supervisor -> subordinates
}

func NewHierarchicalCoordination(broker *MessageBroker) *HierarchicalCoordination {
	return &HierarchicalCoordination{
		broker:    broker,
		hierarchy: make(map[string][]string),
	}
}

func (hc *HierarchicalCoordination) SetHierarchy(supervisor string, subordinates []string) {
	hc.hierarchy[supervisor] = subordinates
}

func (hc *HierarchicalCoordination) Execute(ctx context.Context, agents []Agent, task interface{}) error {
	data := task.(map[string]interface{})
	
	fmt.Printf("[Hierarchical] Starting hierarchical coordination\n")
	
	// Find root supervisors (agents not supervised by others)
	supervised := make(map[string]bool)
	for _, subordinates := range hc.hierarchy {
		for _, sub := range subordinates {
			supervised[sub] = true
		}
	}
	
	for _, agent := range agents {
		if !supervised[agent.ID()] {
			// This is a root supervisor
			if err := hc.delegateTask(agent.ID(), data); err != nil {
				return err
			}
		}
	}
	
	return nil
}

func (hc *HierarchicalCoordination) delegateTask(supervisorID string, data map[string]interface{}) error {
	subordinates, exists := hc.hierarchy[supervisorID]
	if !exists {
		// Leaf node - execute task
		msg := Message{
			From:           "coordinator",
			To:             supervisorID,
			Type:           "execute_task",
			Content:        data,
			ConversationID: generateConversationID(),
			Timestamp:      time.Now(),
		}
		return hc.broker.SendMessage(msg)
	}
	
	// Delegate to subordinates
	fmt.Printf("[Hierarchical] %s delegating to %d subordinates\n", supervisorID, len(subordinates))
	
	for _, subID := range subordinates {
		if err := hc.delegateTask(subID, data); err != nil {
			return err
		}
	}
	
	return nil
}

// CoordinatorAgent manages different coordination patterns
type CoordinatorAgent struct {
	*BaseAgent
	patterns map[string]CoordinationPattern
	broker   *MessageBroker
}

func NewCoordinatorAgent(broker *MessageBroker) *CoordinatorAgent {
	ca := &CoordinatorAgent{
		BaseAgent: NewBaseAgent("coordinator", []string{"coordination", "orchestration"}),
		patterns:  make(map[string]CoordinationPattern),
		broker:    broker,
	}
	
	// Register coordination patterns
	ca.patterns["pipeline"] = NewPipelineCoordination(broker)
	ca.patterns["parallel"] = NewParallelCoordination(broker)
	ca.patterns["hierarchical"] = NewHierarchicalCoordination(broker)
	
	return ca
}

func (ca *CoordinatorAgent) HandleMessage(ctx context.Context, msg Message) (Message, error) {
	switch msg.Type {
	case "coordinate_task":
		return ca.handleCoordinateTask(ctx, msg)
	default:
		return ca.BaseAgent.HandleMessage(ctx, msg)
	}
}

func (ca *CoordinatorAgent) handleCoordinateTask(ctx context.Context, msg Message) (Message, error) {
	request := msg.Content.(map[string]interface{})
	pattern := request["pattern"].(string)
	task := request["task"]
	agentIDs := request["agents"].([]interface{})
	
	// Get agent references
	var agents []Agent
	for _, id := range agentIDs {
		agentID := id.(string)
		ca.broker.mu.RLock()
		if agent, exists := ca.broker.agents[agentID]; exists {
			agents = append(agents, agent)
		}
		ca.broker.mu.RUnlock()
	}
	
	// Execute coordination pattern
	if coordinationPattern, exists := ca.patterns[pattern]; exists {
		if err := coordinationPattern.Execute(ctx, agents, task); err != nil {
			return Message{}, err
		}
		
		response := Message{
			From:           ca.ID(),
			To:             msg.From,
			Type:           "coordination_result",
			Content:        map[string]interface{}{"status": "completed", "pattern": pattern},
			ConversationID: msg.ConversationID,
			Timestamp:      time.Now(),
		}
		
		return response, nil
	}
	
	return Message{}, fmt.Errorf("unknown coordination pattern: %s", pattern)
}

// WorkerAgent that can participate in different coordination patterns
type WorkerAgent struct {
	*BaseAgent
	workType string
}

func NewWorkerAgent(id, workType string) *WorkerAgent {
	return &WorkerAgent{
		BaseAgent: NewBaseAgent(id, []string{"worker", workType}),
		workType:  workType,
	}
}

func (wa *WorkerAgent) HandleMessage(ctx context.Context, msg Message) (Message, error) {
	switch msg.Type {
	case "pipeline_step":
		return wa.handlePipelineStep(msg)
	case "parallel_task":
		return wa.handleParallelTask(msg)
	case "execute_task":
		return wa.handleExecuteTask(msg)
	default:
		return wa.BaseAgent.HandleMessage(ctx, msg)
	}
}

func (wa *WorkerAgent) handlePipelineStep(msg Message) (Message, error) {
	data := msg.Content.(map[string]interface{})
	
	// Simulate processing
	time.Sleep(100 * time.Millisecond)
	
	// Transform data
	result := fmt.Sprintf("%s -> processed by %s", data["input"], wa.ID())
	
	fmt.Printf("[%s] Pipeline step completed: %s\n", wa.ID(), result)
	
	response := Message{
		From:           wa.ID(),
		To:             msg.From,
		Type:           "pipeline_result",
		Content:        map[string]interface{}{"output": result},
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}
	
	return response, nil
}

func (wa *WorkerAgent) handleParallelTask(msg Message) (Message, error) {
	data := msg.Content.(map[string]interface{})
	
	// Simulate processing
	time.Sleep(150 * time.Millisecond)
	
	result := fmt.Sprintf("Parallel processing by %s: %s", wa.ID(), data["input"])
	
	fmt.Printf("[%s] Parallel task completed: %s\n", wa.ID(), result)
	
	response := Message{
		From:           wa.ID(),
		To:             msg.From,
		Type:           "parallel_result",
		Content:        map[string]interface{}{"result": result},
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}
	
	return response, nil
}

func (wa *WorkerAgent) handleExecuteTask(msg Message) (Message, error) {
	data := msg.Content.(map[string]interface{})
	
	// Simulate task execution
	time.Sleep(80 * time.Millisecond)
	
	result := fmt.Sprintf("Task executed by %s (%s): %s", wa.ID(), wa.workType, data["input"])
	
	fmt.Printf("[%s] Task executed: %s\n", wa.ID(), result)
	
	response := Message{
		From:           wa.ID(),
		To:             msg.From,
		Type:           "task_result",
		Content:        map[string]interface{}{"result": result},
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}
	
	return response, nil
}

// CoordinationDemo demonstrates different coordination patterns
func runCoordinationDemo() {
	fmt.Println("\n=== Agent Coordination Patterns Demo ===")
	
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	
	// Create broker and coordinator
	broker := NewMessageBroker()
	coordinator := NewCoordinatorAgent(broker)
	
	// Create worker agents
	worker1 := NewWorkerAgent("worker-1", "preprocessing")
	worker2 := NewWorkerAgent("worker-2", "analysis")
	worker3 := NewWorkerAgent("worker-3", "postprocessing")
	worker4 := NewWorkerAgent("worker-4", "validation")
	
	// Register and start agents
	agents := []Agent{coordinator, worker1, worker2, worker3, worker4}
	for _, agent := range agents {
		broker.RegisterAgent(agent)
		agent.Start(ctx)
	}
	
	time.Sleep(100 * time.Millisecond)
	
	// Demo 1: Pipeline Coordination
	fmt.Println("\n1. Pipeline Coordination:")
	pipelineMsg := Message{
		From: "client",
		To:   "coordinator",
		Type: "coordinate_task",
		Content: map[string]interface{}{
			"pattern": "pipeline",
			"task":    map[string]interface{}{"input": "raw data"},
			"agents":  []interface{}{"worker-1", "worker-2", "worker-3"},
		},
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	broker.SendMessage(pipelineMsg)
	time.Sleep(1 * time.Second)
	
	// Demo 2: Parallel Coordination
	fmt.Println("\n2. Parallel Coordination:")
	parallelMsg := Message{
		From: "client",
		To:   "coordinator",
		Type: "coordinate_task",
		Content: map[string]interface{}{
			"pattern": "parallel",
			"task":    map[string]interface{}{"input": "shared data"},
			"agents":  []interface{}{"worker-1", "worker-2", "worker-3", "worker-4"},
		},
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	broker.SendMessage(parallelMsg)
	time.Sleep(1 * time.Second)
	
	// Demo 3: Hierarchical Coordination
	fmt.Println("\n3. Hierarchical Coordination:")
	hierarchical := coordinator.patterns["hierarchical"].(*HierarchicalCoordination)
	hierarchical.SetHierarchy("worker-1", []string{"worker-2", "worker-3"})
	hierarchical.SetHierarchy("worker-2", []string{"worker-4"})
	
	hierarchicalMsg := Message{
		From: "client",
		To:   "coordinator",
		Type: "coordinate_task",
		Content: map[string]interface{}{
			"pattern": "hierarchical",
			"task":    map[string]interface{}{"input": "hierarchical task"},
			"agents":  []interface{}{"worker-1", "worker-2", "worker-3", "worker-4"},
		},
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	broker.SendMessage(hierarchicalMsg)
	time.Sleep(1 * time.Second)
	
	// Stop agents
	for _, agent := range agents {
		agent.Stop()
	}
	
	fmt.Println("Coordination patterns demo completed!")
}