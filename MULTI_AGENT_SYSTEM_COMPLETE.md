# OpenClaw 多Agent交易系统（续）

## 4. Go服务调用OpenClaw的实现

### Go客户端实现

```go
// 创建Agent客户端
config := agents.AgentConfig{
    BaseURL:    "http://localhost:8080/api/v1",
    APIKey:     "your_openclaw_api_key",
    RedisURL:   "redis://localhost:6379",
    Timeout:    30,
    MaxRetries: 3,
    RetryDelay: 500,
}

client, err := agents.NewAgentClient(config)
if err != nil {
    log.Fatalf("Failed to create agent client: %v", err)
}

// 调用单个Agent
ctx := context.Background()
input := map[string]interface{}{
    "market_id": "market_001",
    "price_data": map[string]interface{}{
        "current_price": 0.65,
        "price_change_24h": 5.2,
    },
    "timestamp": time.Now().Format(time.RFC3339),
}

response, err := client.CallAgent(ctx, "sentiment_agent", input)
if err != nil {
    log.Printf("Agent call failed: %v", err)
} else {
    log.Printf("Agent response: %+v", response.Output)
}

// 运行完整工作流
marketData := agents.MarketData{
    MarketID:     "market_001",
    CurrentPrice: 0.65,
    // ... 其他字段
}

signal, err := client.RunWorkflow(ctx, marketData)
if err != nil {
    log.Printf("Workflow failed: %v", err)
} else {
    log.Printf("Trading signal: %s (confidence: %.2f)", 
        signal.Signal, signal.Confidence)
}
```

### HTTP API端点

```go
// Go服务提供以下API端点：
// POST /api/v1/agents/{agent_id}/run - 调用单个Agent
// POST /api/v1/workflow/run - 运行完整工作流
// GET /api/v1/workflow/status/{market_id} - 获取工作流状态
// GET /api/v1/signals/recent - 获取最近交易信号
```

### Redis消息传递

```go
// 发布到Redis频道
signal := &agents.TradingSignal{
    MarketID:   "market_001",
    Signal:     "BUY",
    Confidence: 0.82,
    // ... 其他字段
}

err := client.PublishToRedis(ctx, agents.ChannelTradingSignals, signal)
if err != nil {
    log.Printf("Failed to publish to Redis: %v", err)
}

// 订阅Redis频道
ch, err := client.SubscribeToRedis(ctx, agents.ChannelAgentOutput)
if err != nil {
    log.Printf("Failed to subscribe: %v", err)
}

for msg := range ch {
    var output map[string]interface{}
    json.Unmarshal([]byte(msg.Payload), &output)
    log.Printf("Received agent output: %v", output)
}
```

## 5. Agent之间的数据传递方式

### 方式1：通过Redis消息队列（推荐）

```go
// 工作流管理器使用Redis传递数据
type WorkflowManager struct {
    agentClient *agents.AgentClient
    workflows   map[string]*agents.AgentWorkflow
}

func (wm *WorkflowManager) runSentimentAgent(marketData agents.MarketData) {
    // 1. 调用sentiment_agent
    analysis, err := wm.agentClient.CallSentimentAgent(ctx, marketData)
    
    // 2. 发布到Redis
    wm.agentClient.PublishToRedis(ctx, 
        agents.ChannelAgentOutput, 
        map[string]interface{}{
            "agent_id": "sentiment_agent",
            "market_id": marketData.MarketID,
            "output": analysis,
        })
    
    // 3. flow_agent监听Redis并处理
}

// flow_agent监听Redis
func (wm *WorkflowManager) subscribeToAgentOutput() {
    ch, _ := wm.agentClient.SubscribeToRedis(ctx, agents.ChannelAgentOutput)
    
    for msg := range ch {
        var data map[string]interface{}
        json.Unmarshal([]byte(msg.Payload), &data)
        
        agentID, _ := data["agent_id"].(string)
        marketID, _ := data["market_id"].(string)
        
        switch agentID {
        case "sentiment_agent":
            // flow_agent处理sentiment结果
            wm.runFlowAgent(marketID, data["output"])
        case "flow_agent":
            // pump_agent处理flow结果
            wm.runPumpAgent(marketID, data["output"])
        case "pump_agent":
            // decision_agent处理所有结果
            wm.runDecisionAgent(marketID)
        }
    }
}
```

### 方式2：通过Go服务直接调用

```go
// 顺序调用工作流
func (wm *WorkflowManager) runSequentialWorkflow(marketData agents.MarketData) (*agents.TradingSignal, error) {
    var sentiment *agents.SentimentAnalysis
    var flow *agents.FlowAnalysis
    var pump *agents.PumpAnalysis
    
    // 1. 情绪分析
    sentiment, err := wm.agentClient.CallSentimentAgent(ctx, marketData)
    if err != nil {
        return nil, fmt.Errorf("sentiment failed: %v", err)
    }
    
    // 2. 资金流分析（使用情绪分析结果）
    flowData := prepareFlowData(marketData.MarketID, sentiment)
    flow, err = wm.agentClient.CallFlowAgent(ctx, flowData)
    if err != nil {
        return nil, fmt.Errorf("flow failed: %v", err)
    }
    
    // 3. 爆拉检测（使用前两个结果）
    pumpData := preparePumpData(marketData.MarketID, sentiment, flow)
    pump, err = wm.agentClient.CallPumpAgent(ctx, pumpData)
    if err != nil {
        return nil, fmt.Errorf("pump failed: %v", err)
    }
    
    // 4. 最终决策（使用所有结果）
    decisionData := agents.DecisionData{
        MarketID:          marketData.MarketID,
        SentimentAnalysis: sentiment,
        FlowAnalysis:      flow,
        PumpAnalysis:      pump,
        CurrentPrice:      marketData.CurrentPrice,
    }
    
    signal, err := wm.agentClient.CallDecisionAgent(ctx, decisionData)
    if err != nil {
        return nil, fmt.Errorf("decision failed: %v", err)
    }
    
    return signal, nil
}
```

### 方式3：通过数据库存储中间结果

```go
// 使用PostgreSQL存储Agent输出
type AgentOutputStore struct {
    db *sql.DB
}

func (s *AgentOutputStore) SaveOutput(marketID, agentID string, output interface{}) error {
    jsonData, _ := json.Marshal(output)
    
    _, err := s.db.Exec(`
        INSERT INTO agent_outputs (market_id, agent_id, output, created_at)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (market_id, agent_id) 
        DO UPDATE SET output = $3, updated_at = $4
    `, marketID, agentID, jsonData, time.Now())
    
    return err
}

func (s *AgentOutputStore) GetOutput(marketID, agentID string) (map[string]interface{}, error) {
    var jsonData []byte
    err := s.db.QueryRow(`
        SELECT output FROM agent_outputs 
        WHERE market_id = $1 AND agent_id = $2
        ORDER BY created_at DESC LIMIT 1
    `, marketID, agentID).Scan(&jsonData)
    
    if err != nil {
        return nil, err
    }
    
    var output map[string]interface{}
    json.Unmarshal(jsonData, &output)
    return output, nil
}

// 工作流使用数据库传递数据
func (wm *WorkflowManager) runWithDatabase(marketData agents.MarketData) {
    // sentiment_agent保存结果到数据库
    sentiment := wm.runSentimentAgent(marketData)
    wm.store.SaveOutput(marketData.MarketID, "sentiment_agent", sentiment)
    
    // flow_agent从数据库读取sentiment结果
    sentimentOutput, _ := wm.store.GetOutput(marketData.MarketID, "sentiment_agent")
    flow := wm.runFlowAgent(marketData.MarketID, sentimentOutput)
    wm.store.SaveOutput(marketData.MarketID, "flow_agent", flow)
    
    // 以此类推...
}
```

## 6. 自动交易集成

### 交易信号格式标准化

```json
{
  "market_id": "market_001",
  "timestamp": "2024-01-01T10:10:25Z",
  "trading_signal": {
    "signal": "BUY",
    "confidence": 0.82,
    "entry_price": 0.65,
    "target_price": 0.72,
    "stop_loss": 0.61,
    "position_size": 1000,
    "risk_reward_ratio": 2.33,
    "timeframe": "SHORT_TERM",
    "rationale": "Strong bullish sentiment combined with capital inflow and no pump signals. Favorable risk-reward.",
    "key_factors": [
      "Bullish sentiment (score: 0.75)",
      "Capital inflow (score: 0.82)",
      "No pump detection",
      "Favorable risk-reward (2.33:1)"
    ],
    "execution_priority": "HIGH"
  },
  "risk_assessment": {
    "overall_risk": "LOW",
    "market_risk": "LOW",
    "liquidity_risk": "LOW",
    "manipulation_risk": "MEDIUM",
    "max_position_size": 10000
  }
}
```

### 交易执行引擎

```go
// 交易执行引擎
type TradingEngine struct {
    agentClient *agents.AgentClient
    orderClient *execution.OrderClient
    signals     chan *agents.TradingSignal
}

func (te *TradingEngine) Start() {
    // 订阅交易信号
    ch, err := te.agentClient.SubscribeToRedis(context.Background(), 
        agents.ChannelTradingSignals)
    if err != nil {
        log.Fatal(err)
    }
    
    go te.processSignals(ch)
}

func (te *TradingEngine) processSignals(ch <-chan *redis.Message) {
    for msg := range ch {
        var signal agents.TradingSignal
        json.Unmarshal([]byte(msg.Payload), &signal)
        
        // 检查信号质量
        if te.validateSignal(&signal) {
            // 执行交易
            te.executeTrade(&signal)
        }
    }
}

func (te *TradingEngine) validateSignal(signal *agents.TradingSignal) bool {
    // 验证规则
    if signal.Confidence < 0.7 {
        log.Printf("Signal rejected: low confidence (%.2f)", signal.Confidence)
        return false
    }
    
    if signal.RiskRewardRatio < 1.5 {
        log.Printf("Signal rejected: poor risk-reward (%.2f)", signal.RiskRewardRatio)
        return false
    }
    
    // 检查市场状态
    if !te.checkMarketConditions(signal.MarketID) {
        log.Printf("Signal rejected: unfavorable market conditions")
        return false
    }
    
    return true
}

func (te *TradingEngine) executeTrade(signal *agents.TradingSignal) {
    log.Printf("Executing trade: %s %s @ %.4f (size: %.0f)", 
        signal.MarketID, signal.Signal, signal.EntryPrice, signal.PositionSize)
    
    // 创建订单
    order := execution.Order{
        MarketID:     signal.MarketID,
        Side:         signal.Signal,
        Size:         signal.PositionSize,
        Price:        signal.EntryPrice,
        StopLoss:     signal.StopLoss,
        TakeProfit:   signal.TargetPrice,
        TimeInForce:  "GTC",
    }
    
    // 提交订单
    result, err := te.orderClient.CreateOrder(context.Background(), order)
    if err != nil {
        log.Printf("Order failed: %v", err)
        return
    }
    
    log.Printf("Order executed: %s", result.OrderID)
    
    // 监控订单
    go te.monitorOrder(result.OrderID, signal)
}
```

## 7. 部署配置

### Docker Compose配置

```yaml
version: '3.8'

services:
  # OpenClaw服务
  openclaw:
    image: openclaw/openclaw:latest
    ports:
      - "8080:8080"
    environment:
      - OPENCLAW_API_KEY=${OPENCLAW_API_KEY}
      - MODEL_PROVIDER=deepseek
      - DEEPSEEK_API_KEY=${DEEPSEEK_API_KEY}
    volumes:
      - ./agents/config:/app/config
    command: ["openclaw", "serve", "--config", "/app/config/agents_config.json"]
  
  # Agent调度服务
  agent-service:
    build:
      context: .
      dockerfile: docker/Dockerfile.agents
    ports:
      - "8082:8082"
    environment:
      - OPENCLAW_URL=http://openclaw:8080
      - OPENCLAW_API_KEY=${OPENCLAW_API_KEY}
      - REDIS_URL=redis://redis:6379
      - DATABASE_URL=postgresql://user:pass@postgres:5432/polymarket
    depends_on:
      - openclaw
      - redis
      - postgres
  
  # Redis
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
  
  # PostgreSQL
  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_DB=polymarket
      - POSTGRES_USER=user
      - POSTGRES_PASSWORD=pass
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./scripts/migrations:/docker-entrypoint-initdb.d
  
  # 交易执行服务
  trading-engine:
    build:
      context: .
      dockerfile: docker/Dockerfile.trading
    environment:
      - POLYMARKET_API_KEY=${POLYMARKET_API_KEY}
      - REDIS_URL=redis://redis:6379
    depends_on:
      - agent-service
      - redis

volumes:
  postgres_data:
```

### 环境变量配置

```bash
# .env文件
OPENCLAW_API_KEY=your_openclaw_key
DEEPSEEK_API_KEY=your_deepseek_key
POLYMARKET_API_KEY=your_polymarket_key

REDIS_URL=redis://localhost:6379
DATABASE_URL=postgresql://user:pass@localhost:5432/polymarket

# Agent配置
SENTIMENT_AGENT_MODEL=deepseek/deepseek-chat
FLOW_AGENT_MODEL=deepseek/deepseek-chat
PUMP_AGENT_MODEL=deepseek/deepseek-chat
DECISION_AGENT_MODEL=deepseek/deepseek-chat

# 交易配置
MAX_POSITION_SIZE=10000
MIN_CONFIDENCE=0.7
MIN_RISK_REWARD=1.5
```

## 8. 监控和日志

### Prometheus指标

```go
// Agent性能指标
var (
    agentCallsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "agent_calls_total",
            Help: "Total number of agent calls",
        },
        []string{"agent_id", "status"},
    )
    
    agentLatency = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "agent_latency_seconds",
            Help: "Agent call latency in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"agent_id"},
    )
    
    signalConfidence = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "trading_signal_confidence",
            Help: "Trading signal confidence",
        },
        []string{"market_id", "signal"},
    )
)

// 在Agent调用时记录指标
func (c *AgentClient) CallAgent(ctx context.Context, agentID string, input map[string]interface{}) (*AgentResponse, error) {
    start := time.Now()
    
    // 调用Agent...
    
    duration := time.Since(start).Seconds()
    agentLatency.WithLabelValues(agentID).Observe(duration)
    
    if err != nil {
        agentCallsTotal.WithLabelValues(agentID, "failed").Inc()
    } else {
        agentCallsTotal.WithLabelValues(agentID, "success").Inc()
    }
    
    return response, err
}
```

### 结构化日志

```json
{
  "timestamp": "2024-01-01T10:10:25Z",
  "level": "INFO",
  "service": "agent-service",
  "market_id": "market_001",
  "agent_id": "sentiment_agent",
  "event": "agent_completed",
  "duration_ms": 1250,
  "confidence": 0.85,
  "sentiment_score": 0.75,
  "recommendation": "BUY"
}
```

## 9. 故障恢复和重试

```go
// 带重试的Agent调用
func (c *AgentClient) CallAgentWithRetry(ctx context.Context, agentID string, input map[string]interface{}, maxRetries int) (*AgentResponse, error) {
    var lastErr error
    
    for i := 0; i <= maxRetries; i++ {
        response, err := c.CallAgent(ctx, agentID, input)
        if err == nil {
            return response, nil
        }
        
        lastErr = err
