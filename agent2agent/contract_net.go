package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Task represents a task to be allocated
type Task struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Requirements map[string]interface{} `json:"requirements"`
	Deadline    time.Time              `json:"deadline"`
}

// Bid represents an agent's bid for a task
type Bid struct {
	AgentID     string                 `json:"agent_id"`
	TaskID      string                 `json:"task_id"`
	Price       float64                `json:"price"`
	EstimatedTime time.Duration        `json:"estimated_time"`
	Capabilities []string              `json:"capabilities"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// Contract represents an awarded contract
type Contract struct {
	TaskID      string    `json:"task_id"`
	AgentID     string    `json:"agent_id"`
	Price       float64   `json:"price"`
	Deadline    time.Time `json:"deadline"`
	Status      string    `json:"status"` // AWARDED, IN_PROGRESS, COMPLETED, FAILED
}

// ContractNetManager implements the Contract Net Protocol
type ContractNetManager struct {
	id           string
	broker       *MessageBroker
	activeTasks  map[string]*Task
	bids         map[string][]Bid
	contracts    map[string]*Contract
	mu           sync.RWMutex
}

func NewContractNetManager(id string, broker *MessageBroker) *ContractNetManager {
	return &ContractNetManager{
		id:          id,
		broker:      broker,
		activeTasks: make(map[string]*Task),
		bids:        make(map[string][]Bid),
		contracts:   make(map[string]*Contract),
	}
}

// AnnounceTask broadcasts a task to all capable agents
func (cnm *ContractNetManager) AnnounceTask(task Task) error {
	cnm.mu.Lock()
	cnm.activeTasks[task.ID] = &task
	cnm.bids[task.ID] = make([]Bid, 0)
	cnm.mu.Unlock()

	// Find agents with required capabilities
	requiredCap := task.Requirements["capability"].(string)
	agents := cnm.broker.FindAgentsByCapability(requiredCap)

	fmt.Printf("[ContractNet] Announcing task %s to %d agents\n", task.ID, len(agents))

	// Send task announcement to all capable agents
	for _, agentID := range agents {
		msg := Message{
			From:           cnm.id,
			To:             agentID,
			Type:           "task_announcement",
			Content:        task,
			ConversationID: generateConversationID(),
			Timestamp:      time.Now(),
		}
		cnm.broker.SendMessage(msg)
	}

	return nil
}

// ReceiveBid processes a bid from an agent
func (cnm *ContractNetManager) ReceiveBid(bid Bid) {
	cnm.mu.Lock()
	defer cnm.mu.Unlock()

	if _, exists := cnm.activeTasks[bid.TaskID]; exists {
		cnm.bids[bid.TaskID] = append(cnm.bids[bid.TaskID], bid)
		fmt.Printf("[ContractNet] Received bid from %s for task %s (price: %.2f)\n", 
			bid.AgentID, bid.TaskID, bid.Price)
	}
}

// EvaluateBids evaluates all bids and awards the contract
func (cnm *ContractNetManager) EvaluateBids(taskID string) (*Contract, error) {
	cnm.mu.Lock()
	defer cnm.mu.Unlock()

	bids, exists := cnm.bids[taskID]
	if !exists || len(bids) == 0 {
		return nil, fmt.Errorf("no bids found for task %s", taskID)
	}

	task := cnm.activeTasks[taskID]

	// Simple evaluation: lowest price wins
	var bestBid Bid
	bestScore := float64(-1)

	for _, bid := range bids {
		// Score based on price (lower is better) and time (faster is better)
		score := 1.0/bid.Price + 1.0/bid.EstimatedTime.Seconds()
		if score > bestScore {
			bestScore = score
			bestBid = bid
		}
	}

	// Award contract
	contract := &Contract{
		TaskID:   taskID,
		AgentID:  bestBid.AgentID,
		Price:    bestBid.Price,
		Deadline: task.Deadline,
		Status:   "AWARDED",
	}

	cnm.contracts[taskID] = contract

	// Send award message
	awardMsg := Message{
		From:           cnm.id,
		To:             bestBid.AgentID,
		Type:           "contract_award",
		Content:        contract,
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	cnm.broker.SendMessage(awardMsg)

	// Send rejection messages to other bidders
	for _, bid := range bids {
		if bid.AgentID != bestBid.AgentID {
			rejectMsg := Message{
				From:           cnm.id,
				To:             bid.AgentID,
				Type:           "contract_rejection",
				Content:        map[string]interface{}{"task_id": taskID},
				ConversationID: generateConversationID(),
				Timestamp:      time.Now(),
			}
			cnm.broker.SendMessage(rejectMsg)
		}
	}

	fmt.Printf("[ContractNet] Awarded task %s to %s (price: %.2f)\n", 
		taskID, bestBid.AgentID, bestBid.Price)

	return contract, nil
}

// BiddingAgent can participate in contract net protocol
type BiddingAgent struct {
	*BaseAgent
	workload     int
	priceBase    float64
	capabilities []string
}

func NewBiddingAgent(id string, capabilities []string, priceBase float64) *BiddingAgent {
	return &BiddingAgent{
		BaseAgent:    NewBaseAgent(id, capabilities),
		workload:     0,
		priceBase:    priceBase,
		capabilities: capabilities,
	}
}

func (ba *BiddingAgent) HandleMessage(ctx context.Context, msg Message) (Message, error) {
	switch msg.Type {
	case "task_announcement":
		return ba.handleTaskAnnouncement(msg)
	case "contract_award":
		return ba.handleContractAward(msg)
	case "contract_rejection":
		return ba.handleContractRejection(msg)
	default:
		return ba.BaseAgent.HandleMessage(ctx, msg)
	}
}

func (ba *BiddingAgent) handleTaskAnnouncement(msg Message) (Message, error) {
	task := msg.Content.(Task)
	
	// Check if we can handle this task
	requiredCap := task.Requirements["capability"].(string)
	canHandle := false
	for _, cap := range ba.capabilities {
		if cap == requiredCap {
			canHandle = true
			break
		}
	}

	if !canHandle {
		return Message{}, fmt.Errorf("cannot handle task %s", task.ID)
	}

	// Calculate bid
	bid := ba.calculateBid(task)

	// Send bid
	bidMsg := Message{
		From:           ba.ID(),
		To:             msg.From,
		Type:           "task_bid",
		Content:        bid,
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}

	fmt.Printf("[%s] Submitting bid for task %s (price: %.2f)\n", 
		ba.ID(), task.ID, bid.Price)

	return bidMsg, nil
}

func (ba *BiddingAgent) calculateBid(task Task) Bid {
	// Simple bidding strategy: base price + workload factor + random factor
	workloadFactor := float64(ba.workload) * 0.1
	randomFactor := rand.Float64() * 0.2
	price := ba.priceBase * (1.0 + workloadFactor + randomFactor)

	estimatedTime := time.Duration(100+rand.Intn(200)) * time.Millisecond

	return Bid{
		AgentID:       ba.ID(),
		TaskID:        task.ID,
		Price:         price,
		EstimatedTime: estimatedTime,
		Capabilities:  ba.capabilities,
		Metadata:      map[string]interface{}{"workload": ba.workload},
	}
}

func (ba *BiddingAgent) handleContractAward(msg Message) (Message, error) {
	contract := msg.Content.(Contract)
	ba.workload++

	fmt.Printf("[%s] Contract awarded for task %s! Starting work...\n", 
		ba.ID(), contract.TaskID)

	// Simulate work
	go ba.executeTask(contract)

	return Message{}, nil
}

func (ba *BiddingAgent) handleContractRejection(msg Message) (Message, error) {
	data := msg.Content.(map[string]interface{})
	taskID := data["task_id"].(string)

	fmt.Printf("[%s] Bid rejected for task %s\n", ba.ID(), taskID)
	return Message{}, nil
}

func (ba *BiddingAgent) executeTask(contract Contract) {
	// Simulate task execution
	executionTime := time.Duration(100+rand.Intn(300)) * time.Millisecond
	time.Sleep(executionTime)

	ba.workload--

	fmt.Printf("[%s] Completed task %s\n", ba.ID(), contract.TaskID)
}

// ContractNetDemo demonstrates the Contract Net Protocol
func runContractNetDemo() {
	fmt.Println("\n=== Contract Net Protocol Demo ===")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Create broker and contract net manager
	broker := NewMessageBroker()
	contractNet := NewContractNetManager("contract-manager", broker)

	// Create bidding agents
	agent1 := NewBiddingAgent("bidder-1", []string{"processing", "analysis"}, 10.0)
	agent2 := NewBiddingAgent("bidder-2", []string{"processing", "computation"}, 12.0)
	agent3 := NewBiddingAgent("bidder-3", []string{"analysis", "reporting"}, 8.0)

	// Register agents
	agents := []Agent{agent1, agent2, agent3}
	for _, agent := range agents {
		broker.RegisterAgent(agent)
		agent.Start(ctx)
	}

	// Create a custom message handler for contract net manager
	contractNetAgent := &BaseAgent{
		id:           contractNet.id,
		capabilities: []string{"contract-management"},
		messageChan:  make(chan Message, 100),
		responses:    make(map[string]chan Message),
	}

	// Override message handling for contract net
	contractNetAgent.HandleMessage = func(ctx context.Context, msg Message) (Message, error) {
		if msg.Type == "task_bid" {
			bid := msg.Content.(Bid)
			contractNet.ReceiveBid(bid)
		}
		return Message{}, nil
	}

	broker.RegisterAgent(contractNetAgent)
	contractNetAgent.Start(ctx)

	time.Sleep(100 * time.Millisecond)

	// Create and announce tasks
	tasks := []Task{
		{
			ID:          "task-1",
			Type:        "data-processing",
			Description: "Process customer data",
			Requirements: map[string]interface{}{
				"capability": "processing",
			},
			Deadline: time.Now().Add(5 * time.Minute),
		},
		{
			ID:          "task-2",
			Type:        "data-analysis",
			Description: "Analyze sales trends",
			Requirements: map[string]interface{}{
				"capability": "analysis",
			},
			Deadline: time.Now().Add(10 * time.Minute),
		},
	}

	for _, task := range tasks {
		contractNet.AnnounceTask(task)
		time.Sleep(500 * time.Millisecond) // Wait for bids

		// Evaluate bids and award contract
		if contract, err := contractNet.EvaluateBids(task.ID); err != nil {
			fmt.Printf("Failed to award contract for task %s: %v\n", task.ID, err)
		} else {
			fmt.Printf("Contract awarded: %+v\n", contract)
		}

		time.Sleep(500 * time.Millisecond)
	}

	// Let tasks execute
	time.Sleep(2 * time.Second)

	// Stop agents
	for _, agent := range agents {
		agent.Stop()
	}
	contractNetAgent.Stop()

	fmt.Println("Contract Net Protocol demo completed!")
}