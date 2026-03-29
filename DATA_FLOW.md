# 数据流设计

## 完整数据流

```
┌─────────────────────────────────────────────────────────────────┐
│                    1. 行情数据获取                              │
└─────────────────────────────────────────────────────────────────┘
WebSocket (Polymarket) → Go Market Service
    ↓
行情数据 (Market Data)
    ↓
数据清洗与处理 (Go Processor)
    ↓
存储到数据库 (PostgreSQL)
    ↓
缓存到 Redis (行情快照)

┌─────────────────────────────────────────────────────────────────┐
│                    2. 决策生成 (多Agent协作)                     │
└─────────────────────────────────────────────────────────────────┘
行情数据 → Analyzer Agent (OpenClaw)
    ↓
分析结果 (Market Analysis)
    ↓
Strategist Agent (OpenClaw)
    ↓
策略计算 (Strategy Calculation)
    ↓
Risk Manager Agent (OpenClaw)
    ↓
风险评估 (Risk Assessment)
    ↓
决策结果 (Trading Decision)

┌─────────────────────────────────────────────────────────────────┐
│                    3. 风控检查 (Go)                             │
└─────────────────────────────────────────────────────────────────┘
决策结果 → Go Risk Engine
    ↓
风控规则检查 (Position Limit, Drawdown, Volatility)
    ↓
风控通过 → 调度中心
风控不通过 → 记录日志、告警

┌─────────────────────────────────────────────────────────────────┐
│                    4. 任务调度 (Go)                              │
└─────────────────────────────────────────────────────────────────┘
风控通过 → Go Scheduler
    ↓
任务分发 (Task Dispatching)
    ↓
任务队列 (Task Queue)
    ↓
Worker选择 (Worker Selection)

┌─────────────────────────────────────────────────────────────────┐
│                    5. 交易执行 (Node.js)                         │
└─────────────────────────────────────────────────────────────────┘
任务 → Node.js Execution Layer
    ↓
订单创建 (Order Creation)
    ↓
交易签名 (Transaction Signing)
    ↓
交易广播 (Transaction Broadcast)
    ↓
交易确认 (Transaction Confirmation)
    ↓
事件监听 (Event Listening)
    ↓
状态更新 (State Update)

┌─────────────────────────────────────────────────────────────────┐
│                    6. 状态更新与监控                            │
└─────────────────────────────────────────────────────────────────┘
订单状态 → PostgreSQL (Order History)
    ↓
交易记录 → PostgreSQL (Trade History)
    ↓
指标更新 → Prometheus (Metrics)
    ↓
日志记录 → Logging System
    ↓
告警通知 (Alert System)
```

## 详细数据流

### 1. 行情数据获取

```go
// Go Market Service
type MarketData struct {
    MarketID      string    `json:"market_id"`
    Price         float64   `json:"price"`
    Volume        float64   `json:"volume"`
    Timestamp     time.Time `json:"timestamp"`
    OrderBook     []Order   `json:"order_book"`
}

// WebSocket处理
func (s *MarketService) handleWebSocket() {
    conn, _ := websocket.Dial(url, "", origin)
    for {
        var data MarketData
        conn.ReadJSON(&data)
        // 处理行情数据
        s.processMarketData(data)
    }
}

// 数据存储
func (s *MarketService) processMarketData(data MarketData) {
    // 存储到PostgreSQL
    s.db.InsertMarketData(data)
    // 缓存到Redis
    s.cache.Set(fmt.Sprintf("market:%s", data.MarketID), data, 5*time.Minute)
}
```

### 2. 决策生成 (OpenClaw Agents)

```yaml
# OpenClaw Agent配置
agents:
  analyzer:
    type: systemEvent
    message: "分析以下市场数据，识别交易机会"
    input: market_data
    output: market_analysis

  strategist:
    type: systemEvent
    message: "基于分析结果，计算最佳交易策略"
    input: market_analysis
    output: strategy_decision

  risk_manager:
    type: systemEvent
    message: "评估策略风险，决定是否执行"
    input: strategy_decision
    output: risk_assessment
```

### 3. 风控检查

```go
// Go Risk Engine
type RiskEngine struct {
    rules []RiskRule
}

func (e *RiskEngine) CheckDecision(decision Decision) (bool, error) {
    // 检查仓位限制
    if !e.checkPositionLimit(decision) {
        return false, errors.New("position limit exceeded")
    }

    // 检查回撤限制
    if !e.checkDrawdownLimit(decision) {
        return false, errors.New("drawdown limit exceeded")
    }

    // 检查波动率限制
    if !e.checkVolatilityLimit(decision) {
        return false, errors.New("volatility limit exceeded")
    }

    return true, nil
}
```

### 4. 任务调度

```go
// Go Scheduler
type Task struct {
    ID        string
    Type      string  // "create_order", "cancel_order", etc.
    Data      []byte
    Priority  int
    Status    string  // "pending", "processing", "completed", "failed"
    CreatedAt time.Time
}

func (s *Scheduler) Dispatch(task Task) error {
    // 将任务加入队列
    s.queue.Push(task)

    // 分配给Worker
    s.assignToWorker(task)

    return nil
}
```

### 5. 交易执行

```javascript
// Node.js Execution Layer
const ethers = require('ethers');

class ExecutionLayer {
    constructor(config) {
        this.provider = new ethers.providers.JsonRpcProvider(config.rpcUrl);
        this.wallet = new ethers.Wallet(config.privateKey, this.provider);
        this.contract = new ethers.Contract(config.contractAddress, abi, this.wallet);
    }

    async createOrder(orderData) {
        try {
            // 构建交易
            const tx = await this.contract.createOrder(
                orderData.marketId,
                orderData.side,
                orderData.size,
                orderData.price
            );

            // 等待确认
            const receipt = await tx.wait();

            return {
                success: true,
                txHash: receipt.transactionHash,
                orderId: receipt.logs[0].args.orderId
            };
        } catch (error) {
            return {
                success: false,
                error: error.message
            };
        }
    }

    async cancelOrder(orderId) {
        const tx = await this.contract.cancelOrder(orderId);
        const receipt = await tx.wait();
        return {
            success: true,
            txHash: receipt.transactionHash
        };
    }
}
```

### 6. 状态更新与监控

```go
// Go Storage
func (s *Storage) SaveOrder(order Order) error {
    // 存储订单
    s.db.InsertOrder(order)

    // 更新指标
    s.metrics.RecordOrder(order.Type)

    // 记录日志
    s.logger.Info("Order saved",
        "order_id", order.ID,
        "type", order.Type,
        "status", order.Status)
}

// Prometheus Metrics
var (
    ordersCreated = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "orders_created_total",
            Help: "Total number of orders created",
        },
        []string{"market_id", "side"},
    )

    ordersExecuted = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "orders_executed_total",
            Help: "Total number of orders executed",
        },
        []string{"market_id", "side"},
    )
)
```

## 数据流转时序图

```
时间线:
T0: 行情数据到达
T1: Analyzer Agent分析行情
T2: Strategist Agent计算策略
T3: Risk Manager Agent评估风险
T4: 风控引擎检查
T5: 调度中心分发任务
T6: Node.js执行交易
T7: 区块链确认
T8: 状态更新到数据库
T9: 监控系统更新指标
```

## 关键数据结构

### 行情数据
```go
type MarketData struct {
    MarketID      string    `json:"market_id"`
    Title         string    `json:"title"`
    Description   string    `json:"description"`
    ClosePrice    float64   `json:"close_price"`
    OpenPrice     float64   `json:"open_price"`
    HighPrice     float64   `json:"high_price"`
    LowPrice      float64   `json:"low_price"`
    Volume        float64   `json:"volume"`
    Timestamp     time.Time `json:"timestamp"`
    OrderBook     OrderBook `json:"order_book"`
}
```

### 交易决策
```go
type Decision struct {
    ID          string    `json:"id"`
    MarketID    string    `json:"market_id"`
    Side        string    `json:"side"` // "buy" or "sell"
    Size        float64   `json:"size"`
    Price       float64   `json:"price"`
    Strategy    string    `json:"strategy"`
    Confidence  float64   `json:"confidence"`
    RiskScore   float64   `json:"risk_score"`
    Timestamp   time.Time `json:"timestamp"`
}
```

### 订单
```go
type Order struct {
    ID           string    `json:"id"`
    MarketID     string    `json:"market_id"`
    Side         string    `json:"side"`
    Size         float64   `json:"size"`
    Price        float64   `json:"price"`
    Status       string    `json:"status"` // "pending", "filled", "cancelled"
    TxHash       string    `json:"tx_hash"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
```

## 数据安全保障

1. **数据加密**: 敏感数据（私钥、API密钥）加密存储
2. **访问控制**: API密钥、JWT认证
3. **审计日志**: 所有操作可追溯
4. **数据备份**: 定期备份PostgreSQL
5. **容灾方案**: 主从复制、故障转移
