package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-redis/redis/v8"
)

// AgentClient handles communication with OpenClaw agents
type AgentClient struct {
	baseURL     string
	apiKey      string
	httpClient  *http.Client
	redisClient *redis.Client
}

// AgentRequest represents a request to an agent
type AgentRequest struct {
	AgentID   string                 `json:"agent_id"`
	Input     map[string]interface{} `json:"input"`
	SessionID string                 `json:"session_id,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// AgentResponse represents a response from an agent
type AgentResponse struct {
	AgentID   string                 `json:"agent_id"`
	Output    map[string]interface{} `json:"output"`
	SessionID string                 `json:"session_id,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Error     string                 `json:"error,omitempty"`
}

// AgentConfig holds agent configuration
type AgentConfig struct {
	BaseURL     string `json:"base_url"`
	APIKey      string `json:"api_key"`
	RedisURL    string `json:"redis_url"`
	Timeout     int    `json:"timeout"` // seconds
	MaxRetries  int    `json:"max_retries"`
	RetryDelay  int    `json:"retry_delay"` // milliseconds
}

// NewAgentClient creates a new agent client
func NewAgentClient(config AgentConfig) (*AgentClient, error) {
	// Create HTTP client
	httpClient := &http.Client{
		Timeout: time.Duration(config.Timeout) * time.Second,
	}

	// Create Redis client if URL provided
	var redisClient *redis.Client
	if config.RedisURL != "" {
		opt, err := redis.ParseURL(config.RedisURL)
		if err != nil {
			return nil, fmt.Errorf("failed to parse Redis URL: %v", err)
		}
		redisClient = redis.NewClient(opt)
	}

	return &AgentClient{
		baseURL:     config.BaseURL,
		apiKey:      config.APIKey,
		httpClient:  httpClient,
		redisClient: redisClient,
	}, nil
}

// CallAgent calls a specific agent with input data
func (c *AgentClient) CallAgent(ctx context.Context, agentID string, input map[string]interface{}) (*AgentResponse, error) {
	request := AgentRequest{
		AgentID:  agentID,
		Input:    input,
		Metadata: map[string]interface{}{
			"source": "go_service",
			"timestamp": time.Now().Format(time.RFC3339),
		},
	}

	// Convert to JSON
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", 
		fmt.Sprintf("%s/api/v1/agents/%s/run", c.baseURL, agentID), 
		bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	}

	// Send request with retries
	var resp *http.Response
	for i := 0; i <= 3; i++ {
		resp, err = c.httpClient.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			break
		}
		
		if i < 3 {
			log.Printf("Agent call failed (attempt %d/%d): %v", i+1, 3, err)
			time.Sleep(time.Duration(500*(i+1)) * time.Millisecond)
			continue
		}
		
		if err != nil {
			return nil, fmt.Errorf("failed to call agent after retries: %v", err)
		} else {
			return nil, fmt.Errorf("agent returned status %d", resp.StatusCode)
		}
	}
	defer resp.Body.Close()

	// Parse response
	var response AgentResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	response.Timestamp = time.Now()
	return &response, nil
}

// CallSentimentAgent calls the sentiment analysis agent
func (c *AgentClient) CallSentimentAgent(ctx context.Context, marketData MarketData) (*SentimentAnalysis, error) {
	input := map[string]interface{}{
		"market_id": marketData.MarketID,
		"market_title": marketData.MarketTitle,
		"price_data": map[string]interface{}{
			"current_price": marketData.CurrentPrice,
			"price_change_24h": marketData.PriceChange24h,
			"price_history": marketData.PriceHistory,
			"price_trend": marketData.PriceTrend,
		},
		"volume_data": map[string]interface{}{
			"current_volume": marketData.CurrentVolume,
			"volume_change_24h": marketData.VolumeChange24h,
		},
		"order_book": map[string]interface{}{
			"bid_ask_ratio": marketData.BidAskRatio,
			"order_imbalance": marketData.OrderImbalance,
		},
		"sentiment_sources": map[string]interface{}{
			"news_headlines": marketData.NewsHeadlines,
			"social_mentions": marketData.SocialMentions,
			"sentiment_score": marketData.ExternalSentiment,
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	resp, err := c.CallAgent(ctx, "sentiment_agent", input)
	if err != nil {
		return nil, fmt.Errorf("failed to call sentiment agent: %v", err)
	}

	// Parse sentiment analysis from response
	var analysis SentimentAnalysis
	if output, ok := resp.Output["sentiment_analysis"].(map[string]interface{}); ok {
		analysis.MarketID = marketData.MarketID
		analysis.Timestamp = resp.Timestamp
		
		if val, ok := output["overall_sentiment"].(string); ok {
			analysis.OverallSentiment = val
		}
		if val, ok := output["sentiment_score"].(float64); ok {
			analysis.SentimentScore = val
		}
		if val, ok := output["confidence"].(float64); ok {
			analysis.Confidence = val
		}
		if val, ok := output["recommendation"].(string); ok {
			analysis.Recommendation = val
		}
		if val, ok := output["summary"].(string); ok {
			analysis.Summary = val
		}
	}

	return &analysis, nil
}

// CallFlowAgent calls the money flow analysis agent
func (c *AgentClient) CallFlowAgent(ctx context.Context, flowData FlowData) (*FlowAnalysis, error) {
	input := map[string]interface{}{
		"market_id": flowData.MarketID,
		"transaction_data": map[string]interface{}{
			"total_transactions": flowData.TotalTransactions,
			"large_transaction_count": flowData.LargeTransactionCount,
			"buy_sell_ratio": flowData.BuySellRatio,
			"recent_transactions": flowData.RecentTransactions,
		},
		"order_flow": map[string]interface{}{
			"bid_volume": flowData.BidVolume,
			"ask_volume": flowData.AskVolume,
			"order_imbalance": flowData.OrderImbalance,
		},
		"smart_money_indicators": map[string]interface{}{
			"whale_activity": flowData.WhaleActivity,
			"institutional_flow": flowData.InstitutionalFlow,
			"retail_sentiment": flowData.RetailSentiment,
		},
		"volume_analysis": map[string]interface{}{
			"total_volume_24h": flowData.TotalVolume24h,
			"buy_volume_24h": flowData.BuyVolume24h,
			"sell_volume_24h": flowData.SellVolume24h,
			"volume_trend": flowData.VolumeTrend,
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	resp, err := c.CallAgent(ctx, "flow_agent", input)
	if err != nil {
		return nil, fmt.Errorf("failed to call flow agent: %v", err)
	}

	// Parse flow analysis from response
	var analysis FlowAnalysis
	if output, ok := resp.Output["flow_analysis"].(map[string]interface{}); ok {
		analysis.MarketID = flowData.MarketID
		analysis.Timestamp = resp.Timestamp
		
		if val, ok := output["money_flow_score"].(float64); ok {
			analysis.MoneyFlowScore = val
		}
		if val, ok := output["flow_direction"].(string); ok {
			analysis.FlowDirection = val
		}
		if val, ok := output["confidence"].(float64); ok {
			analysis.Confidence = val
		}
		if val, ok := output["recommendation"].(string); ok {
			analysis.Recommendation = val
		}
		if val, ok := output["summary"].(string); ok {
			analysis.Summary = val
		}
	}

	return &analysis, nil
}

// CallPumpAgent calls the pump detection agent
func (c *AgentClient) CallPumpAgent(ctx context.Context, pumpData PumpData) (*PumpAnalysis, error) {
	input := map[string]interface{}{
		"market_id": pumpData.MarketID,
		"pump_detection_data": map[string]interface{}{
			"volume_spike": pumpData.VolumeSpike,
			"buy_pressure": pumpData.BuyPressure,
			"price_change": pumpData.PriceChange,
			"pump_score": pumpData.PumpScore,
			"is_pumping": pumpData.IsPumping,
			"confidence": pumpData.Confidence,
		},
		"additional_metrics": map[string]interface{}{
			"volume_consistency": pumpData.VolumeConsistency,
			"trade_imbalance": pumpData.TradeImbalance,
			"large_order_clustering": pumpData.LargeOrderClustering,
			"price_acceleration": pumpData.PriceAcceleration,
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	resp, err := c.CallAgent(ctx, "pump_agent", input)
	if err != nil {
		return nil, fmt.Errorf("failed to call pump agent: %v", err)
	}

	// Parse pump analysis from response
	var analysis PumpAnalysis
	if output, ok := resp.Output["pump_analysis"].(map[string]interface{}); ok {
		analysis.MarketID = pumpData.MarketID
		analysis.Timestamp = resp.Timestamp
		
		if val, ok := output["pump_detected"].(bool); ok {
			analysis.PumpDetected = val
		}
		if val, ok := output["pump_confidence"].(float64); ok {
			analysis.PumpConfidence = val
		}
		if val, ok := output["risk_level"].(string); ok {
			analysis.RiskLevel = val
		}
		if val, ok := output["recommended_action"].(string); ok {
			analysis.RecommendedAction = val
		}
		if val, ok := output["summary"].(string); ok {
			analysis.Summary = val
		}
	}

	return &analysis, nil
}

// CallDecisionAgent calls the decision agent with all analyses
func (c *AgentClient) CallDecisionAgent(ctx context.Context, decisionData DecisionData) (*TradingSignal, error) {
	input := map[string]interface{}{
		"market_id": decisionData.MarketID,
		"sentiment_analysis": decisionData.SentimentAnalysis,
		"flow_analysis": decisionData.FlowAnalysis,
		"pump_analysis": decisionData.PumpAnalysis,
		"market_context": map[string]interface{}{
			"current_price": decisionData.CurrentPrice,
			"low_24h": decisionData.Low24h,
			"high_24h": decisionData.High24h,
			"liquidity_score": decisionData.LiquidityScore,
			"volatility_score": decisionData.VolatilityScore,
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	resp, err := c.CallAgent(ctx, "decision_agent", input)
	if err != nil {
		return nil, fmt.Errorf("failed to call decision agent: %v", err)
	}

	// Parse trading signal from response
	var signal TradingSignal
	if output, ok := resp.Output["trading_signal"].(map[string]interface{}); ok {
		signal.MarketID = decisionData.MarketID
		signal.Timestamp = resp.Timestamp
		
		if val, ok := output["signal"].(string); ok {
			signal.Signal = val
		}
		if val, ok := output["confidence"].(float64); ok {
			signal.Confidence = val
		}
		if val, ok := output["entry_price"].(float64); ok {
			signal.EntryPrice = val
		}
		if val, ok := output["target_price"].(float64); ok {
			signal.TargetPrice = val
		}
		if val, ok := output["stop_loss"].(float64); ok {
			signal.StopLoss = val
		}
		if val, ok := output["position_size"].(float64); ok {
			signal.PositionSize = val
		}
		if val, ok := output["risk_reward_ratio"].(float64); ok {
			signal.RiskRewardRatio = val
		}
		if val, ok := output["rationale"].(string); ok {
			signal.Rationale = val
		}
	}

	return &signal, nil
}

// PublishToRedis publishes data to Redis channel
func (c *AgentClient) PublishToRedis(ctx context.Context, channel string, data interface{}) error {
	if c.redisClient == nil {
		return fmt.Errorf("redis client not configured")
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %v", err)
	}

	return c.redisClient.Publish(ctx, channel, jsonData).Err()
}

// SubscribeToRedis subscribes to Redis channel
func (c *AgentClient) SubscribeToRedis(ctx context.Context, channel string) (<-chan *redis.Message, error) {
	if c.redisClient == nil {
		return nil, fmt.Errorf("redis client not configured")
	}

	pubsub := c.redisClient.Subscribe(ctx, channel)
	return pubsub.Channel(), nil
}

// RunWorkflow runs the complete agent workflow
func (c *AgentClient) RunWorkflow(ctx context.Context, marketData MarketData) (*TradingSignal, error) {
	log.Printf("Starting agent workflow for market: %s", marketData.MarketID)

	// 1. Sentiment Analysis
	log.Printf("Step 1: Running sentiment analysis")
	sentiment, err := c.CallSentimentAgent(ctx, marketData)
	if err != nil {
		return nil, fmt.Errorf("sentiment analysis failed: %v", err)
	}
	log.Printf("Sentiment: %s (score: %.2f, confidence: %.2f)", 
		sentiment.OverallSentiment, sentiment.SentimentScore, sentiment.Confidence)

	// 2. Flow Analysis
	log.Printf("Step 2: Running flow analysis")
	flowData := FlowData{
		MarketID: marketData.MarketID,
		// Populate with actual flow data
	}
	flow, err := c.CallFlowAgent(ctx, flowData)
	if err != nil {
		return nil, fmt.Errorf("flow analysis failed: %v", err)
	}
	log.Printf("Flow: %s (score: %.2f, confidence: %.2f)", 
		flow.FlowDirection, flow.MoneyFlowScore, flow.Confidence)

	// 3. Pump Analysis
	log.Printf("Step 3: Running pump analysis")
	pumpData := PumpData{
		MarketID: marketData.MarketID,
		// Populate with actual pump detection data
	}
	pump, err := c.CallPumpAgent(ctx, pumpData)
	if err != nil {
		return nil, fmt.Errorf("pump analysis failed: %v", err)
	}
	log.Printf("Pump: detected=%v (confidence: %.2f, risk: %s)", 
		pump.PumpDetected, pump.PumpConfidence, pump.RiskLevel)

	// 4. Decision Making
	log.Printf("Step 4: Making trading decision")
	decisionData := DecisionData{
		MarketID: marketData.MarketID,
		SentimentAnalysis: sentiment,
		FlowAnalysis: flow,
		PumpAnalysis: pump,
		CurrentPrice: marketData.CurrentPrice,
		// Populate other fields
	}
	signal, err := c.CallDecisionAgent(ctx, decisionData)
	if err != nil {
		return nil, fmt.Errorf("decision making failed: %v", err)
	}

	log.Printf("Workflow completed: Signal=%s, Confidence=%.2f",