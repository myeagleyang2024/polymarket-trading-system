package agents

import (
	"time"
)

// MarketData represents market data for sentiment analysis
type MarketData struct {
	MarketID          string    `json:"market_id"`
	MarketTitle       string    `json:"market_title"`
	CurrentPrice      float64   `json:"current_price"`
	PriceChange24h    float64   `json:"price_change_24h"`
	PriceHistory      []PricePoint `json:"price_history"`
	PriceTrend        string    `json:"price_trend"`
	CurrentVolume     float64   `json:"current_volume"`
	VolumeChange24h   float64   `json:"volume_change_24h"`
	BidAskRatio       float64   `json:"bid_ask_ratio"`
	OrderImbalance    float64   `json:"order_imbalance"`
	NewsHeadlines     []string  `json:"news_headlines"`
	SocialMentions    int       `json:"social_mentions"`
	ExternalSentiment float64   `json:"external_sentiment"`
	Timestamp         time.Time `json:"timestamp"`
}

// PricePoint represents a price data point
type PricePoint struct {
	Timestamp time.Time `json:"timestamp"`
	Price     float64   `json:"price"`
}

// FlowData represents money flow data
type FlowData struct {
	MarketID              string           `json:"market_id"`
	TotalTransactions     int              `json:"total_transactions"`
	LargeTransactionCount int              `json:"large_transaction_count"`
	BuySellRatio          float64          `json:"buy_sell_ratio"`
	RecentTransactions    []Transaction    `json:"recent_transactions"`
	BidVolume             float64          `json:"bid_volume"`
	AskVolume             float64          `json:"ask_volume"`
	OrderImbalance        float64          `json:"order_imbalance"`
	WhaleActivity         string           `json:"whale_activity"`
	InstitutionalFlow     string           `json:"institutional_flow"`
	RetailSentiment       string           `json:"retail_sentiment"`
	TotalVolume24h        float64          `json:"total_volume_24h"`
	BuyVolume24h          float64          `json:"buy_volume_24h"`
	SellVolume24h         float64          `json:"sell_volume_24h"`
	VolumeTrend           string           `json:"volume_trend"`
	Timestamp             time.Time        `json:"timestamp"`
}

// Transaction represents a market transaction
type Transaction struct {
	Timestamp   time.Time `json:"timestamp"`
	Price       float64   `json:"price"`
	Size        float64   `json:"size"`
	Side        string    `json:"side"`
	Address     string    `json:"address"`
	IsLarge     bool      `json:"is_large"`
	AddressType string    `json:"address_type"`
}

// PumpData represents pump detection data
type PumpData struct {
	MarketID             string    `json:"market_id"`
	VolumeSpike          float64   `json:"volume_spike"`
	BuyPressure          float64   `json:"buy_pressure"`
	PriceChange          float64   `json:"price_change"`
	PumpScore            float64   `json:"pump_score"`
	IsPumping            bool      `json:"is_pumping"`
	Confidence           float64   `json:"confidence"`
	VolumeConsistency    float64   `json:"volume_consistency"`
	TradeImbalance       float64   `json:"trade_imbalance"`
	LargeOrderClustering float64   `json:"large_order_clustering"`
	PriceAcceleration    float64   `json:"price_acceleration"`
	Timestamp            time.Time `json:"timestamp"`
}

// DecisionData represents data for decision making
type DecisionData struct {
	MarketID          string          `json:"market_id"`
	SentimentAnalysis *SentimentAnalysis `json:"sentiment_analysis"`
	FlowAnalysis      *FlowAnalysis      `json:"flow_analysis"`
	PumpAnalysis      *PumpAnalysis      `json:"pump_analysis"`
	CurrentPrice      float64         `json:"current_price"`
	Low24h            float64         `json:"low_24h"`
	High24h           float64         `json:"high_24h"`
	LiquidityScore    float64         `json:"liquidity_score"`
	VolatilityScore   float64         `json:"volatility_score"`
	Timestamp         time.Time       `json:"timestamp"`
}

// SentimentAnalysis represents sentiment analysis results
type SentimentAnalysis struct {
	MarketID          string    `json:"market_id"`
	Timestamp         time.Time `json:"timestamp"`
	OverallSentiment  string    `json:"overall_sentiment"`
	SentimentScore    float64   `json:"sentiment_score"`
	Confidence        float64   `json:"confidence"`
	KeyFactors        []Factor  `json:"key_factors"`
	NewsSentiment     SentimentDetail `json:"news_sentiment"`
	SocialSentiment   SentimentDetail `json:"social_sentiment"`
	MarketSentiment   SentimentDetail `json:"market_sentiment"`
	Summary           string    `json:"summary"`
	Recommendation    string    `json:"recommendation"`
}

// Factor represents a key factor in analysis
type Factor struct {
	Factor  string  `json:"factor"`
	Impact  string  `json:"impact"`
	Weight  float64 `json:"weight"`
	Details string  `json:"details"`
}

// SentimentDetail represents detailed sentiment information
type SentimentDetail struct {
	Score    float64 `json:"score"`
	Count    int     `json:"count"`
	Trend    string  `json:"trend"`
	Details  string  `json:"details"`
}

// FlowAnalysis represents money flow analysis results
type FlowAnalysis struct {
	MarketID               string           `json:"market_id"`
	Timestamp              time.Time        `json:"timestamp"`
	MoneyFlowScore         float64          `json:"money_flow_score"`
	FlowDirection          string           `json:"flow_direction"`
	Confidence             float64          `json:"confidence"`
	LargeTransactionAnalysis LargeTransactionAnalysis `json:"large_transaction_analysis"`
	OrderFlowAnalysis      OrderFlowAnalysis `json:"order_flow_analysis"`
	SmartMoneyAnalysis     SmartMoneyAnalysis `json:"smart_money_analysis"`
	VolumeAnalysis         VolumeAnalysis   `json:"volume_analysis"`
	RiskAssessment         RiskAssessment   `json:"risk_assessment"`
	Summary                string           `json:"summary"`
	Recommendation         string           `json:"recommendation"`
	NextExpectedMove       ExpectedMove     `json:"next_expected_move"`
}

// LargeTransactionAnalysis represents analysis of large transactions
type LargeTransactionAnalysis struct {
	LargeBuyCount   int     `json:"large_buy_count"`
	LargeSellCount  int     `json:"large_sell_count"`
	NetLargeFlow    float64 `json:"net_large_flow"`
	Trend           string  `json:"trend"`
	AverageSize     float64 `json:"average_size"`
	Concentration   float64 `json:"concentration"`
}

// OrderFlowAnalysis represents order flow analysis
type OrderFlowAnalysis struct {
	BidAskRatio     float64 `json:"bid_ask_ratio"`
	OrderImbalance  float64 `json:"order_imbalance"`
	Pressure        string  `json:"pressure"`
	Depth           float64 `json:"depth"`
	Spread          float64 `json:"spread"`
}

// SmartMoneyAnalysis represents smart money analysis
type SmartMoneyAnalysis struct {
	WhaleActivity      string  `json:"whale_activity"`
	InstitutionalBias  string  `json:"institutional_bias"`
	RetailVsSmart      string  `json:"retail_vs_smart"`
	SmartMoneyScore    float64 `json:"smart_money_score"`
	Accumulation       bool    `json:"accumulation"`
}

// VolumeAnalysis represents volume analysis
type VolumeAnalysis struct {
	VolumeTrend   string          `json:"volume_trend"`
	VolumeQuality string          `json:"volume_quality"`
	Breakdown     VolumeBreakdown `json:"breakdown"`
	Anomalies     []string        `json:"anomalies"`
}

// VolumeBreakdown represents volume breakdown
type VolumeBreakdown struct {
	BuyPercentage  float64 `json:"buy_percentage"`
	SellPercentage float64 `json:"sell_percentage"`
	NeutralVolume  float64 `json:"neutral_volume"`
}

// RiskAssessment represents risk assessment
type RiskAssessment struct {
	OverallRisk       string  `json:"overall_risk"`
	MarketRisk        string  `json:"market_risk"`
	LiquidityRisk     string  `json:"liquidity_risk"`
	ManipulationRisk  string  `json:"manipulation_risk"`
	FlowStability     string  `json:"flow_stability"`
	MaxPositionSize   float64 `json:"max_position_size"`
}

// ExpectedMove represents expected market move
type ExpectedMove struct {
	Direction   string  `json:"direction"`
	Confidence  float64 `json:"confidence"`
	Timeframe   string  `json:"timeframe"`
	Magnitude   float64 `json:"magnitude"`
	Probability float64 `json:"probability"`
}

// PumpAnalysis represents pump detection results
type PumpAnalysis struct {
	MarketID         string    `json:"market_id"`
	Timestamp        time.Time `json:"timestamp"`
	PumpDetected     bool      `json:"pump_detected"`
	PumpConfidence   float64   `json:"pump_confidence"`
	RiskLevel        string    `json:"risk_level"`
	ManipulationType string    `json:"manipulation_type"`
	KeyIndicators    []Indicator `json:"key_indicators"`
	TimeSinceStart   string    `json:"time_since_start"`
	ExpectedDuration string    `json:"expected_duration"`
	RecommendedAction string   `json:"recommended_action"`
	Summary          string    `json:"summary"`
}

// Indicator represents a pump detection indicator
type Indicator struct {
	Name      string  `json:"name"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Status    string  `json:"status"`
	Weight    float64 `json:"weight"`
}

// TradingSignal represents final trading signal
type TradingSignal struct {
	MarketID         string    `json:"market_id"`
	Timestamp        time.Time `json:"timestamp"`
	Signal           string    `json:"signal"`
	Confidence       float64   `json:"confidence"`
	EntryPrice       float64   `json:"entry_price"`
	TargetPrice      float64   `json:"target_price"`
	StopLoss         float64   `json:"stop_loss"`
	PositionSize     float64   `json:"position_size"`
	RiskRewardRatio  float64   `json:"risk_reward_ratio"`
	Timeframe        string    `json:"timeframe"`
	Rationale        string    `json:"rationale"`
	KeyFactors       []string  `json:"key_factors"`
	ExecutionPriority string   `json:"execution_priority"`
	RiskAssessment   RiskAssessment `json:"risk_assessment"`
}

// AgentWorkflow orchestrates the multi-agent workflow
type AgentWorkflow struct {
	MarketID      string          `json:"market_id"`
	StartTime     time.Time       `json:"start_time"`
	EndTime       time.Time       `json:"end_time"`
	Status        string          `json:"status"`
	Steps         []WorkflowStep  `json:"steps"`
	FinalSignal   *TradingSignal  `json:"final_signal"`
	Errors        []string        `json:"errors"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// WorkflowStep represents a step in the workflow
type WorkflowStep struct {
	AgentID      string                 `json:"agent_id"`
	StartTime    time.Time              `json:"start_time"`
	EndTime      time.Time              `json:"end_time"`
	Status       string                 `json:"status"`
	Input        map[string]interface{} `json:"input"`
	Output       map[string]interface{} `json:"output"`
	Error        string                 `json:"error,omitempty"`
	Duration     time.Duration          `json:"duration"`
}

// AgentMetrics tracks agent performance metrics
type AgentMetrics struct {
	AgentID           string    `json:"agent_id"`
	TotalCalls        int64     `json:"total_calls"`
	SuccessfulCalls   int64     `json:"successful_calls"`
	FailedCalls       int64     `json:"failed_calls"`
	AverageLatency    float64   `json:"average_latency"`
	LastCallTime      time.Time `json:"last_call_time"`
	ErrorRate         float64   `json:"error_rate"`
	TokensUsed        int64     `json:"tokens_used"`
	Cost              float64   `json:"cost"`
}

// WebhookPayload represents webhook payload for agent output
type WebhookPayload struct {
	EventType   string                 `json:"event_type"`
	AgentID     string                 `json:"agent_id"`
	MarketID    string                 `json:"market_id"`
	Timestamp   time.Time              `json:"timestamp"`
	Data        map[string]interface{} `json:"data"`
	Signature   string                 `json:"signature,omitempty"`
}

// Constants for agent configuration
const (
	// Agent IDs
	AgentIDSentiment = "sentiment_agent"
	AgentIDFlow      = "flow_agent"
	AgentIDPump      = "pump_agent"
	AgentIDDecision  = "decision_agent"

	// Signal types
	SignalBuy       = "BUY"
	SignalSell      = "SELL"
	SignalHold      = "HOLD"
	SignalStrongBuy = "STRONG_BUY"
	SignalStrongSell = "STRONG_SELL"

	// Risk levels
	RiskLow      = "LOW"
	RiskMedium   = "MEDIUM"
	RiskHigh     = "HIGH"
	RiskCritical = "CRITICAL"

	// Confidence levels
	ConfidenceLow    = 0.0
	ConfidenceMedium = 0.5
	ConfidenceHigh   = 0.8

	// Workflow status
	WorkflowPending   = "PENDING"
	WorkflowRunning   = "RUNNING"
	WorkflowCompleted = "COMPLETED"
	WorkflowFailed    = "FAILED"

	// Redis channels
	ChannelAgentInput  = "agent:input"
	ChannelAgentOutput = "agent:output"
	ChannelTradingSignals = "trading:signals"
	ChannelAlerts     = "alerts"
)