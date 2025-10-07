package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
)

// Message represents communication between agents
type Message struct {
	From           string      `json:"from"`
	To             string      `json:"to"`
	Type           string      `json:"type"`
	Content        interface{} `json:"content"`
	ConversationID string      `json:"conversation_id"`
	Timestamp      time.Time   `json:"timestamp"`
}

// Agent interface defines basic agent capabilities
type Agent interface {
	ID() string
	Capabilities() []string
	HandleMessage(ctx context.Context, msg Message) (Message, error)
	Start(ctx context.Context) error
	Stop() error
}

// BaseAgent provides common agent functionality
type BaseAgent struct {
	id           string
	capabilities []string
	messageChan  chan Message
	responses    map[string]chan Message
	mu           sync.RWMutex
	running      bool
}

func NewBaseAgent(id string, capabilities []string) *BaseAgent {
	return &BaseAgent{
		id:           id,
		capabilities: capabilities,
		messageChan:  make(chan Message, 100),
		responses:    make(map[string]chan Message),
	}
}

func (ba *BaseAgent) ID() string {
	return ba.id
}

func (ba *BaseAgent) Capabilities() []string {
	return ba.capabilities
}

func (ba *BaseAgent) Start(ctx context.Context) error {
	ba.running = true
	go ba.messageLoop(ctx)
	fmt.Printf("[%s] Agent started\n", ba.id)
	return nil
}

func (ba *BaseAgent) Stop() error {
	ba.running = false
	close(ba.messageChan)
	fmt.Printf("[%s] Agent stopped\n", ba.id)
	return nil
}

func (ba *BaseAgent) messageLoop(ctx context.Context) {
	for {
		select {
		case msg := <-ba.messageChan:
			if response, err := ba.HandleMessage(ctx, msg); err == nil {
				ba.sendResponse(msg.ConversationID, response)
			}
		case <-ctx.Done():
			return
		}
	}
}

func (ba *BaseAgent) sendResponse(conversationID string, response Message) {
	ba.mu.RLock()
	if ch, exists := ba.responses[conversationID]; exists {
		select {
		case ch <- response:
		default:
		}
	}
	ba.mu.RUnlock()
}

// MessageBroker handles message routing between agents
type MessageBroker struct {
	agents map[string]Agent
	mu     sync.RWMutex
}

func NewMessageBroker() *MessageBroker {
	return &MessageBroker{
		agents: make(map[string]Agent),
	}
}

func (mb *MessageBroker) RegisterAgent(agent Agent) {
	mb.mu.Lock()
	defer mb.mu.Unlock()
	mb.agents[agent.ID()] = agent
	fmt.Printf("[Broker] Registered agent: %s with capabilities: %v\n", 
		agent.ID(), agent.Capabilities())
}

func (mb *MessageBroker) SendMessage(msg Message) error {
	mb.mu.RLock()
	defer mb.mu.RUnlock()
	
	if agent, exists := mb.agents[msg.To]; exists {
		select {
		case agent.(*BaseAgent).messageChan <- msg:
			return nil
		default:
			return fmt.Errorf("agent %s message queue full", msg.To)
		}
	}
	return fmt.Errorf("agent %s not found", msg.To)
}

func (mb *MessageBroker) FindAgentsByCapability(capability string) []string {
	mb.mu.RLock()
	defer mb.mu.RUnlock()
	
	var agentIDs []string
	for id, agent := range mb.agents {
		for _, cap := range agent.Capabilities() {
			if cap == capability {
				agentIDs = append(agentIDs, id)
				break
			}
		}
	}
	return agentIDs
}

// Specialized Agents

// RouterAgent routes messages to appropriate agents
type RouterAgent struct {
	*BaseAgent
	broker *MessageBroker
}

func NewRouterAgent(broker *MessageBroker) *RouterAgent {
	return &RouterAgent{
		BaseAgent: NewBaseAgent("router", []string{"routing", "discovery"}),
		broker:    broker,
	}
}

func (ra *RouterAgent) HandleMessage(ctx context.Context, msg Message) (Message, error) {
	switch msg.Type {
	case "route_request":
		return ra.handleRouteRequest(msg)
	case "capability_query":
		return ra.handleCapabilityQuery(msg)
	default:
		return Message{}, fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (ra *RouterAgent) handleRouteRequest(msg Message) (Message, error) {
	request := msg.Content.(map[string]interface{})
	capability := request["capability"].(string)
	
	agents := ra.broker.FindAgentsByCapability(capability)
	
	response := Message{
		From:           ra.ID(),
		To:             msg.From,
		Type:           "route_response",
		Content:        map[string]interface{}{"agents": agents},
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}
	
	fmt.Printf("[%s] Found %d agents for capability '%s'\n", 
		ra.ID(), len(agents), capability)
	return response, nil
}

func (ra *RouterAgent) handleCapabilityQuery(msg Message) (Message, error) {
	allCapabilities := make(map[string][]string)
	
	ra.broker.mu.RLock()
	for id, agent := range ra.broker.agents {
		allCapabilities[id] = agent.Capabilities()
	}
	ra.broker.mu.RUnlock()
	
	response := Message{
		From:           ra.ID(),
		To:             msg.From,
		Type:           "capability_response",
		Content:        allCapabilities,
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}
	
	return response, nil
}

// ProcessingAgent handles data processing tasks
type ProcessingAgent struct {
	*BaseAgent
	processingDelay time.Duration
}

func NewProcessingAgent(id string, delay time.Duration) *ProcessingAgent {
	return &ProcessingAgent{
		BaseAgent:       NewBaseAgent(id, []string{"processing", "computation"}),
		processingDelay: delay,
	}
}

func (pa *ProcessingAgent) HandleMessage(ctx context.Context, msg Message) (Message, error) {
	switch msg.Type {
	case "process_data":
		return pa.handleProcessData(msg)
	default:
		return Message{}, fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (pa *ProcessingAgent) handleProcessData(msg Message) (Message, error) {
	data := msg.Content.(map[string]interface{})
	input := data["input"].(string)
	
	// Simulate processing time
	time.Sleep(pa.processingDelay)
	
	result := fmt.Sprintf("Processed: %s (by %s)", input, pa.ID())
	
	response := Message{
		From:           pa.ID(),
		To:             msg.From,
		Type:           "process_result",
		Content:        map[string]interface{}{"result": result},
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}
	
	fmt.Printf("[%s] Processed data: %s\n", pa.ID(), input)
	return response, nil
}

// StorageAgent handles data storage operations
type StorageAgent struct {
	*BaseAgent
	storage map[string]interface{}
	mu      sync.RWMutex
}

func NewStorageAgent(id string) *StorageAgent {
	return &StorageAgent{
		BaseAgent: NewBaseAgent(id, []string{"storage", "persistence"}),
		storage:   make(map[string]interface{}),
	}
}

func (sa *StorageAgent) HandleMessage(ctx context.Context, msg Message) (Message, error) {
	switch msg.Type {
	case "store_data":
		return sa.handleStoreData(msg)
	case "retrieve_data":
		return sa.handleRetrieveData(msg)
	default:
		return Message{}, fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (sa *StorageAgent) handleStoreData(msg Message) (Message, error) {
	data := msg.Content.(map[string]interface{})
	key := data["key"].(string)
	value := data["value"]
	
	sa.mu.Lock()
	sa.storage[key] = value
	sa.mu.Unlock()
	
	response := Message{
		From:           sa.ID(),
		To:             msg.From,
		Type:           "store_result",
		Content:        map[string]interface{}{"success": true, "key": key},
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}
	
	fmt.Printf("[%s] Stored data with key: %s\n", sa.ID(), key)
	return response, nil
}

func (sa *StorageAgent) handleRetrieveData(msg Message) (Message, error) {
	data := msg.Content.(map[string]interface{})
	key := data["key"].(string)
	
	sa.mu.RLock()
	value, exists := sa.storage[key]
	sa.mu.RUnlock()
	
	response := Message{
		From:           sa.ID(),
		To:             msg.From,
		Type:           "retrieve_result",
		Content:        map[string]interface{}{"key": key, "value": value, "found": exists},
		ConversationID: msg.ConversationID,
		Timestamp:      time.Now(),
	}
	
	fmt.Printf("[%s] Retrieved data for key: %s (found: %v)\n", sa.ID(), key, exists)
	return response, nil
}

// ClientAgent simulates a client making requests
type ClientAgent struct {
	*BaseAgent
	broker *MessageBroker
}

func NewClientAgent(broker *MessageBroker) *ClientAgent {
	return &ClientAgent{
		BaseAgent: NewBaseAgent("client", []string{"client"}),
		broker:    broker,
	}
}

func (ca *ClientAgent) HandleMessage(ctx context.Context, msg Message) (Message, error) {
	// Client typically doesn't handle incoming messages in this example
	return Message{}, nil
}

func (ca *ClientAgent) RequestProcessing(data string) error {
	// First, find processing agents
	routeMsg := Message{
		From:           ca.ID(),
		To:             "router",
		Type:           "route_request",
		Content:        map[string]interface{}{"capability": "processing"},
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	
	if err := ca.broker.SendMessage(routeMsg); err != nil {
		return err
	}
	
	// Wait for response (simplified - in real implementation, use proper async handling)
	time.Sleep(100 * time.Millisecond)
	
	// Send processing request to first available agent
	processMsg := Message{
		From:           ca.ID(),
		To:             "processor-1", // Simplified - should use discovered agent
		Type:           "process_data",
		Content:        map[string]interface{}{"input": data},
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	
	return ca.broker.SendMessage(processMsg)
}

func generateConversationID() string {
	return fmt.Sprintf("conv_%d", time.Now().UnixNano())
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Create message broker
	broker := NewMessageBroker()

	// Create agents
	router := NewRouterAgent(broker)
	processor1 := NewProcessingAgent("processor-1", 200*time.Millisecond)
	processor2 := NewProcessingAgent("processor-2", 300*time.Millisecond)
	storage := NewStorageAgent("storage-1")
	client := NewClientAgent(broker)

	// Register agents with broker
	broker.RegisterAgent(router)
	broker.RegisterAgent(processor1)
	broker.RegisterAgent(processor2)
	broker.RegisterAgent(storage)
	broker.RegisterAgent(client)

	// Start agents
	agents := []Agent{router, processor1, processor2, storage, client}
	for _, agent := range agents {
		if err := agent.Start(ctx); err != nil {
			log.Printf("Failed to start agent %s: %v", agent.ID(), err)
		}
	}

	// Give agents time to start
	time.Sleep(100 * time.Millisecond)

	fmt.Println("\n=== Agent-to-Agent Communication Demo ===")

	// Demo 1: Capability discovery
	fmt.Println("\n1. Capability Discovery:")
	capabilityMsg := Message{
		From:           "client",
		To:             "router",
		Type:           "capability_query",
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	broker.SendMessage(capabilityMsg)

	// Demo 2: Data processing request
	fmt.Println("\n2. Data Processing Request:")
	client.RequestProcessing("Hello, Agent World!")

	// Demo 3: Storage operations
	fmt.Println("\n3. Storage Operations:")
	storeMsg := Message{
		From:           "client",
		To:             "storage-1",
		Type:           "store_data",
		Content:        map[string]interface{}{"key": "test_key", "value": "test_value"},
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	broker.SendMessage(storeMsg)

	retrieveMsg := Message{
		From:           "client",
		To:             "storage-1",
		Type:           "retrieve_data",
		Content:        map[string]interface{}{"key": "test_key"},
		ConversationID: generateConversationID(),
		Timestamp:      time.Now(),
	}
	broker.SendMessage(retrieveMsg)

	// Let the system run for a while
	time.Sleep(2 * time.Second)

	// Stop all agents
	fmt.Println("\n=== Shutting Down Agents ===")
	for _, agent := range agents {
		agent.Stop()
	}

	fmt.Println("Basic demo completed!")

	// Run additional demos
	runContractNetDemo()
	runCoordinationDemo()

	fmt.Println("\n=== All Agent-to-Agent Demos Completed ===")
}