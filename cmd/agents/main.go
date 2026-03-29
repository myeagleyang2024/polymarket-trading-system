package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"polymarket-trading/internal/agents"
	"polymarket-trading/internal/market"
)

var (
	configFile = flag.String("config", "configs/agents.yaml", "Configuration file")
	port       = flag.String("port", "8082", "HTTP port")
	debug      = flag.Bool("debug", false, "Enable debug logging")
)

func main() {
	flag.Parse()

	// Load configuration
	config, err := loadConfig(*configFile)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if *debug {
		log.Printf("Configuration loaded: %+v", config)
	}

	// Create agent client
	agentClient, err := agents.NewAgentClient(config.AgentConfig)
	if err != nil {
		log.Fatalf("Failed to create agent client: %v", err)
	}

	// Create workflow manager
	workflowManager := NewWorkflowManager(agentClient, config)

	// Create HTTP server
	server := NewHTTPServer(workflowManager, *port)

	// Start services
	log.Println("Starting agent service...")

	// Start workflow manager
	if err := workflowManager.Start(); err != nil {
		log.Fatalf("Failed to start workflow manager: %v", err)
	}
	defer workflowManager.Stop()

	// Start HTTP server
	go func() {
		log.Printf("HTTP server starting on port %s", *port)
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Println("Shutdown signal received")

	// Shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	workflowManager.Stop()
	log.Println("Agent service stopped")
}

// WorkflowManager manages agent workflows
type WorkflowManager struct {
	agentClient *agents.AgentClient
	config      Config
	workflows   map[string]*agents.AgentWorkflow
	mu          sync.RWMutex
	running     bool
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewWorkflowManager creates a new workflow manager
func NewWorkflowManager(client *agents.AgentClient, config Config) *WorkflowManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &WorkflowManager{
		agentClient: client,
		config:      config,
		workflows:   make(map[string]*agents.AgentWorkflow),
		running:     false,
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start starts the workflow manager
func (wm *WorkflowManager) Start() error {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	if wm.running {
		return fmt.Errorf("workflow manager already running")
	}

	wm.running = true

	// Start market data listener
	go wm.listenToMarketData()

	// Start Redis subscriber
	if wm.agentClient.RedisClient() != nil {
		go wm.subscribeToRedis()
	}

	log.Println("Workflow manager started")
	return nil
}

// Stop stops the workflow manager
func (wm *WorkflowManager) Stop() {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	if !wm.running {
		return
	}

	wm.cancel()
	wm.running = false
	log.Println("Workflow manager stopped")
}

// listenToMarketData listens for market data updates
func (wm *WorkflowManager) listenToMarketData() {
	// In a real implementation, this would connect to market data stream
	// For now, we'll simulate with a ticker
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-wm.ctx.Done():
			return
		case <-ticker.C:
			// Simulate market data
			wm.processMarketData(simulateMarketData())
		}
	}
}

// subscribeToRedis subscribes to Redis channels
func (wm *WorkflowManager) subscribeToRedis() {
	// Subscribe to agent output channel
	ch, err := wm.agentClient.SubscribeToRedis(wm.ctx, agents.ChannelAgentOutput)
	if err != nil {
		log.Printf("Failed to subscribe to Redis: %v", err)
		return
	}

	for {
		select {
		case <-wm.ctx.Done():
			return
		case msg := <-ch:
			wm.handleRedisMessage(msg)
		}
	}
}

// handleRedisMessage handles Redis messages
func (wm *WorkflowManager) handleRedisMessage(msg *redis.Message) {
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(msg.Payload), &payload); err != nil {
		log.Printf("Failed to unmarshal Redis message: %v", err)
		return
	}

	agentID, _ := payload["agent_id"].(string)
	marketID, _ := payload["market_id"].(string)

	log.Printf("Received message from agent %s for market %s", agentID, marketID)

	// Store agent output
	wm.storeAgentOutput(agentID, marketID, payload)

	// Check if all agents have completed
	if wm.checkAllAgentsComplete(marketID) {
		wm.runDecisionAgent(marketID)
	}
}

// processMarketData processes incoming market data
func (wm *WorkflowManager) processMarketData(marketData agents.MarketData) {
	log.Printf("Processing market data for %s: price=$%.4f", 
		marketData.MarketID, marketData.CurrentPrice)

	// Start workflow for this market
	workflow := &agents.AgentWorkflow{
		MarketID:  marketData.MarketID,
		StartTime: time.Now(),
		Status:    agents.WorkflowRunning,
		Steps:     []agents.WorkflowStep{},
		Metadata: map[string]interface{}{
			"price": marketData.CurrentPrice,
			"volume": marketData.CurrentVolume,
		},
	}

	wm.mu.Lock()
	wm.workflows[marketData.MarketID] = workflow
	wm.mu.Unlock()

	// Run sentiment agent
	go wm.runSentimentAgent(marketData)
}

// runSentimentAgent runs the sentiment analysis agent
func (wm *WorkflowManager) runSentimentAgent(marketData agents.MarketData) {
	step := agents.WorkflowStep{
		AgentID:   agents.AgentIDSentiment,
		StartTime: time.Now(),
		Status:    agents.WorkflowRunning,
		Input:     map[string]interface{}{},
	}

	ctx, cancel := context.WithTimeout(wm.ctx, 30*time.Second)
	defer cancel()

	// Call sentiment agent
	analysis, err := wm.agentClient.CallSentimentAgent(ctx, marketData)
	if err != nil {
		step.Status = agents.WorkflowFailed
		step.Error = err.Error()
		log.Printf("Sentiment agent failed for %s: %v", marketData.MarketID, err)
	} else {
		step.Status = agents.WorkflowCompleted
		step.Output = map[string]interface{}{
			"sentiment_analysis": analysis,
		}
		log.Printf("Sentiment analysis completed for %s: %s (score: %.2f)", 
			marketData.MarketID, analysis.OverallSentiment, analysis.SentimentScore)
	}

	step.EndTime = time.Now()
	step.Duration = step.EndTime.Sub(step.StartTime)

	// Update workflow
	wm.updateWorkflowStep(marketData.MarketID, step)

	// Publish to Redis
	if err := wm.agentClient.PublishToRedis(wm.ctx, 
		agents.ChannelAgentOutput, step.Output); err != nil {
		log.Printf("Failed to publish to Redis: %v", err)
	}

	// Run flow agent
	go wm.runFlowAgent(marketData.MarketID)
}

// runFlowAgent runs the flow analysis agent
func (wm *WorkflowManager) runFlowAgent(marketID string) {
	step := agents.WorkflowStep{
		AgentID:   agents.AgentIDFlow,
		StartTime: time.Now(),
		Status:    agents.WorkflowRunning,
		Input:     map[string]interface{}{},
	}

	ctx, cancel := context.WithTimeout(wm.ctx, 30*time.Second)
	defer cancel()

	// Get flow data (in real implementation, this would come from market service)
	flowData := simulateFlowData(marketID)

	// Call flow agent
	analysis, err := wm.agentClient.CallFlowAgent(ctx, flowData)
	if err != nil {
		step.Status = agents.WorkflowFailed
		step.Error = err.Error()
		log.Printf("Flow agent failed for %s: %v", marketID, err)
	} else {
		step.Status = agents.WorkflowCompleted
		step.Output = map[string]interface{}{
			"flow_analysis": analysis,
		}
		log.Printf("Flow analysis completed for %s: %s (score: %.2f)", 
			marketID, analysis.FlowDirection, analysis.MoneyFlowScore)
	}

	step.EndTime = time.Now()
	step.Duration = step.EndTime.Sub(step.StartTime)

	// Update workflow
	wm.updateWorkflowStep(marketID, step)

	// Publish to Redis
	if err := wm.agentClient.PublishToRedis(wm.ctx, 
		agents.ChannelAgentOutput, step.Output); err != nil {
		log.Printf("Failed to publish to Redis: %v", err)
	}

	// Run pump agent
	go wm.runPumpAgent(marketID)
}

// runPumpAgent runs the pump detection agent
func (wm *WorkflowManager) runPumpAgent(marketID string) {
	step := agents.WorkflowStep{
		AgentID:   agents.AgentIDPump,
		StartTime: time.Now(),
		Status:    agents.WorkflowRunning,
		Input:     map[string]interface{}{},
	}

	ctx, cancel := context.WithTimeout(wm.ctx, 30*time.Second)
	defer cancel()

	// Get pump detection data
	pumpData := simulatePumpData(marketID)

	// Call pump agent
	analysis, err := wm.agentClient.CallPumpAgent(ctx, pumpData)
	if err != nil {
		step.Status = agents.WorkflowFailed
		step.Error = err.Error()
		log.Printf("Pump agent failed for %s: %v", marketID, err)
	} else {
		step.Status = agents.WorkflowCompleted
		step.Output = map[string]interface{}{
			"pump_analysis": analysis,
		}
		log.Printf("Pump analysis completed for %s: detected=%v (confidence: %.2f)", 
			marketID, analysis.PumpDetected, analysis.PumpConfidence)
	}

	step.EndTime = time.Now()
	step.Duration = step.EndTime.Sub(step.StartTime)

	// Update workflow
	wm.updateWorkflowStep(marketID, step)

	// Publish to Redis
	if err := wm.agentClient.PublishToRedis(wm.ctx, 
		agents.ChannelAgentOutput, step.Output); err != nil {
		log.Printf("Failed to publish to Redis: %v", err)
	}
}

// runDecisionAgent runs the decision agent
func (wm *WorkflowManager) runDecisionAgent(marketID string) {
	step := agents.WorkflowStep{
		AgentID:   agents.AgentIDDecision,
		StartTime: time.Now(),
		Status:    agents.WorkflowRunning,
		Input:     map[string]interface{}{},
	}

	ctx, cancel := context.WithTimeout(wm.ctx, 30*time.Second)
	defer cancel()

	// Get all analyses
	sentiment := wm.getAgentOutput(marketID, agents.AgentIDSentiment)
	flow := wm.getAgentOutput(marketID, agents.AgentIDFlow)
	pump := wm.getAgentOutput(marketID, agents.AgentIDPump)

	// Prepare decision data
	decisionData := agents.DecisionData{
		MarketID: marketID,
		// These would be populated from actual analyses
		CurrentPrice: 100.0, // Example
		Low24h:       95.0,
		High24h:      105.0,
		LiquidityScore: 0.8,
		VolatilityScore: 0.3,
		Timestamp:    time.Now(),
	}

	// Call decision agent
	signal, err := wm.agentClient.CallDecisionAgent(ctx, decisionData)
	if err != nil {
		step.Status = agents.WorkflowFailed
		step.Error = err.Error()
		log.Printf("Decision agent failed for %s: %v", marketID, err)
	} else {
		step.Status = agents.WorkflowCompleted
		step.Output = map[string]interface{}{
			"trading_signal": signal,
		}
		log.Printf("Trading signal generated for %s: %s (confidence: %.2f)", 
			marketID, signal.Signal, signal.Confidence)

		// Publish trading signal
		if err := wm.agentClient.PublishToRedis(wm.ctx, 
			agents.ChannelTradingSignals, signal); err != nil {
			log.Printf("Failed to publish trading signal: %v", err)
		}
	}

	step.EndTime = time.Now()
	step.Duration = step.EndTime.Sub(step.StartTime)

	// Update workflow
	wm.updateWorkflowStep(marketID, step)

	// Complete workflow
	wm.completeWorkflow(marketID, signal)
}

// updateWorkflowStep updates a workflow step
func (wm *WorkflowManager) updateWorkflowStep(marketID string, step agents.WorkflowStep) {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	if workflow, exists := wm.workflows[marketID]; exists {
		workflow.Steps = append(workflow.Steps, step)
	}
}

// getAgentOutput gets agent output from workflow
func (wm *WorkflowManager) getAgentOutput(marketID, agentID string) map[string]interface{} {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	if workflow, exists := wm.workflows[marketID]; exists {
		for _, step := range workflow.Steps {
			if step.AgentID == agentID && step.Status == agents.WorkflowCompleted {
				return step.Output
			}
		}
	}
	return nil
}

// checkAllAgentsComplete checks if all agents have completed
func (wm *WorkflowManager) checkAllAgentsComplete(marketID string) bool {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	if workflow, exists := wm.workflows[marketID]; exists {
		completed := 0
		for _, step := range workflow.Steps {
			if step.Status == agents.WorkflowCompleted {
				completed++
			}
		}
		return completed >= 3 // sentiment, flow, pump
	}
	return false
}

// storeAgentOutput stores agent output
func (wm *WorkflowManager) storeAgentOutput(agentID, marketID string, output map[string]interface{}) {
	// In a real implementation, this would store in database
	log.Printf("Storing output from %s for %s", agentID, marketID)
}

// completeWorkflow completes a workflow
func (wm *WorkflowManager) completeWorkflow(marketID string, signal *agents.TradingSignal) {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	if workflow, exists := wm.workflows[marketID]; exists {
		workflow.EndTime = time.Now()
		workflow.Status = agents.WorkflowCompleted
		workflow.FinalSignal = signal
		log.Printf("Workflow completed for %s in %v", 
			marketID, workflow.EndTime.Sub(workflow.StartTime))
	}
}

// simulateMarketData simulates market data
func simulateMarketData() agents.MarketData {
	return agents.MarketData{
		MarketID:        "market_001",
		MarketTitle:     "Will Bitcoin reach $100k by 2025?",
		CurrentPrice:    0.65,
		PriceChange24h:  5.2,
		CurrentVolume:   125000,
		VolumeChange24h: 15.3,
		BidAskRatio:     1.2,
		OrderImbalance:  0.15,
		NewsHeadlines: []string{
			"Bitcoin ETF inflows hit record high",
			"Major bank announces crypto custody services",
			"Regulatory clarity improves market sentiment",
		},
		SocialMentions:    1250,
		ExternalSentiment: 0.7,
		Timestamp:         time.Now(),
	}
}

// simulateFlowData simulates flow data
func simulateFlowData(marketID string) agents.FlowData {
	return agents.FlowData{
		MarketID:              marketID,
		TotalTransactions:     1250,
		LargeTransactionCount: 45,
		BuySellRatio:          1.8,
		BidVolume:             85000,
		AskVolume:             40000,
		OrderImbalance:        0.36,
		WhaleActivity:         "HIGH",
	