# OpenClaw 多Agent交易系统

## 概述

一个完整的基于OpenClaw的多Agent交易系统，对实时行情进行智能分析并输出可执行的交易信号。系统包含4个专业Agent，通过标准化JSON格式进行数据传递。

## 系统架构

```
┌─────────────────────────────────────────────────────┐
│               实时行情数据流                          │
│  (WebSocket → Go Market Service)                    │
└─────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────┐
│               Agent调度中心 (Go)                      │
│  - 接收市场数据                                       │
│  - 调用OpenClaw Agents                               │
│  - 管理Agent工作流                                    │
└─────────────────────────────────────────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        ▼                     ▼                     ▼
┌──────────────┐    ┌──────────────┐    ┌──────────────┐
│ sentiment    │    │ flow_agent   │    │ pump_agent   │
│ _agent       │    │ (资金流分析)  │    │ (爆拉检测)    │
└──────────────┘    └──────────────┘    └──────────────┘
        │                     │                     │
        └─────────────────────┼─────────────────────┘
                              ▼
┌─────────────────────────────────────────────────────┐
│            decision_agent (最终决策)                  │
│  - 综合所有分析结果                                    │
│  - 生成交易信号                                        │
└─────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────┐
│               交易执行引擎                            │
│  - 接收交易信号                                       │
│  - 执行自动交易                                       │
└─────────────────────────────────────────────────────┘
```

## 1. OpenClaw JSON配置

### 完整配置文件
```json
{
  "name": "polymarket-trading-agents",
  "version": "1.0.0",
  "description": "Multi-agent trading system for Polymarket",
  "workflow": {
    "name": "market_analysis_workflow",
    "description": "Real-time market analysis workflow",
    "steps": [
      {
        "agent": "sentiment_agent",
        "trigger": "market_data_updated",
        "output_to": ["flow_agent", "decision_agent"]
      },
      {
        "agent": "flow_agent",
        "trigger": "sentiment_analysis_complete",
        "output_to": ["pump_agent", "decision_agent"]
      },
      {
        "agent": "pump_agent",
        "trigger": "flow_analysis_complete",
        "output_to": ["decision_agent"]
      },
      {
        "agent": "decision_agent",
        "trigger": "all_analyses_complete",
        "output_to": ["trading_engine"]
      }
    ]
  }
}
```

## 2. 每个Agent的Prompt（完整）

### sentiment_agent (情绪分析Agent)

**System Prompt:**
```
You are a market sentiment analysis expert specializing in prediction markets and crypto. Analyze the given market data and external sentiment sources to determine overall market sentiment. Consider: 1) Price momentum and trends, 2) Order book imbalance, 3) News sentiment, 4) Social media buzz, 5) Market structure. Output a structured analysis with confidence scores.
```

**User Prompt Template:**
```
Analyze market sentiment for {market_id} ({market_title}).

Price Data:
- Current: ${current_price}
- 24h Change: {price_change_24h}%
- Recent trend: {price_trend}

Volume Data:
- Current: {current_volume}
- 24h Change: {volume_change_24h}%

Order Book:
- Bid/Ask Ratio: {bid_ask_ratio}
- Imbalance: {order_imbalance}

Sentiment Sources:
{news_headlines}
Social Mentions: {social_mentions}
External Sentiment: {sentiment_score}

Provide a comprehensive sentiment analysis with specific factors and confidence levels.
```

### flow_agent (资金流分析Agent)

**System Prompt:**
```
You are a money flow analysis expert. Analyze transaction patterns, identify smart money movements, and detect unusual capital flows in prediction markets. Focus on: 1) Large transaction patterns, 2) Order flow dynamics, 3) Smart money indicators, 4) Volume quality, 5) Flow stability. Provide actionable insights for trading decisions.
```

**User Prompt Template:**
```
Analyze money flow for {market_id}.

Transaction Data (last 60 minutes):
- Total Transactions: {total_transactions}
- Large Transactions (>$10k): {large_transaction_count}
- Buy/Sell Ratio: {buy_sell_ratio}

Order Flow:
- Bid Volume: {bid_volume}
- Ask Volume: {ask_volume}
- Imbalance: {order_imbalance}

Smart Money Indicators:
- Whale Activity: {whale_activity}
- Institutional Flow: {institutional_flow}
- Retail Sentiment: {retail_sentiment}

Volume Analysis:
- Total 24h Volume: ${total_volume_24h}
- Buy Volume: ${buy_volume_24h}
- Sell Volume: ${sell_volume_24h}
- Trend: {volume_trend}

Provide detailed money flow analysis with risk assessment and expected market moves.
```

### pump_agent (爆拉检测Agent)

**System Prompt:**
```
You are a market manipulation detection expert. Analyze price and volume patterns to identify potential pump and dump schemes, wash trading, and other manipulative activities. Focus on: 1) Volume spikes, 2) Buy pressure anomalies, 3) Price acceleration, 4) Trade patterns, 5) Historical comparisons. Be conservative - only flag clear manipulation signals.
```

**User Prompt Template:**
```
Detect potential pump/dump activity for {market_id}.

Pump Detection Metrics:
- Volume Spike: {volume_spike}x (current/average)
- Buy Pressure: {buy_pressure}%
- Price Change: {price_change}%
- Algorithmic Pump Score: {pump_score}/1.0
- Algorithmic Detection: {is_pumping}
- Confidence: {confidence}

Additional Context:
- Volume Consistency: {volume_consistency}
- Trade Imbalance: {trade_imbalance}
- Large Order Clustering: {large_order_clustering}
- Price Acceleration: {price_acceleration}

Determine if this is likely market manipulation and provide confidence level.
```

### decision_agent (最终决策Agent)

**System Prompt:**
```
You are a quantitative trading strategist. Synthesize inputs from sentiment, flow, and pump analysis to make final trading decisions. Consider: 1) Signal convergence, 2) Risk-reward ratio, 3) Position sizing, 4) Entry/exit timing, 5) Stop-loss levels. Output specific, executable trading signals.
```

**User Prompt Template:**
```
Make trading decision for {market_id}.

Input Analyses:

1. Sentiment Analysis:
- Overall: {sentiment_overall}
- Score: {sentiment_score}/1.0
- Confidence: {sentiment_confidence}
- Recommendation: {sentiment_recommendation}

2. Flow Analysis:
- Flow Direction: {flow_direction}
- Score: {flow_score}/1.0
- Confidence: {flow_confidence}
- Recommendation: {flow_recommendation}

3. Pump Analysis:
- Pump Score: {pump_score}/1.0
- Is Pumping: {is_pumping}
- Confidence: {pump_confidence}
- Risk Level: {pump_risk}

Market Context:
- Current Price: ${current_price}
- 24h Range: ${low_24h} - ${high_24h}
- Liquidity: {liquidity_score}
- Volatility: {volatility_score}

Generate specific trading signal with entry, target, stop-loss, and position size.
```

## 3. 每个Agent的输入输出JSON格式

### sentiment_agent 输入格式
```json
{
  "market_id": "market_001",
  "market_title": "Will Bitcoin reach $100k by 2025?",
  "price_data": {
    "current_price": 0.65,
    "price_change_24h": 5.2,
    "price_history": [
      {"timestamp": "2024-01-01T10:00:00Z", "price": 0.60},
      {"timestamp": "2024-01-01T10:05:00Z", "price": 0.62}
    ],
    "price_trend": "UP"
  },
  "volume_data": {
    "current_volume": 125000,
    "volume_change_24h": 15.3
  },
  "order_book": {
    "bid_ask_ratio": 1.2,
    "order_imbalance": 0.15
  },
  "sentiment_sources": {
    "news_headlines": ["Bitcoin ETF inflows hit record high"],
    "social_mentions": 1250,
    "sentiment_score": 0.7
  },
  "timestamp": "2024-01-01T10:10:00Z"
}
```

### sentiment_agent 输出格式
```json
{
  "market_id": "market_001",
  "timestamp": "2024-01-01T10:10:05Z",
  "sentiment_analysis": {
    "overall_sentiment": "BULLISH",
    "sentiment_score": 0.75,
    "confidence": 0.85,
    "key_factors": [
      {
        "factor": "Price Momentum",
        "impact": "POSITIVE",
        "weight": 0.3,
        "details": "5.2% price increase in 24h"
      }
    ],
    "news_sentiment": {
      "score": 0.8,
      "headline_count": 3,
      "trend": "INCREASING"
    },
    "social_sentiment": {
      "score": 0.7,
      "mention_count": 1250,
      "engagement_rate": 0.12
    },
    "market_sentiment": {
      "score": 0.75,
      "order_book_imbalance": 0.15,
      "price_momentum": "UP"
    },
    "summary": "Strong bullish sentiment driven by ETF inflows and positive news",
    "recommendation": "BUY"
  }
}
```

### flow_agent 输入格式
```json
{
  "market_id": "market_001",
  "transaction_data": {
    "total_transactions": 1250,
    "large_transaction_count": 45,
    "buy_sell_ratio": 1.8,
    "recent_transactions": [
      {
        "timestamp": "2024-01-01T10:09:00Z",
        "price": 0.65,
        "size": 5000,
        "side": "buy",
        "address": "0xabc123",
        "is_large": true,
        "address_type": "whale"
      }
    ]
  },
  "order_flow": {
    "bid_volume": 85000,
    "ask_volume": 40000,
    "order_imbalance": 0.36
  },
  "smart_money_indicators": {
    "whale_activity": "HIGH",
    "institutional_flow": "NET_BUY",
    "retail_sentiment": "GREED"
  },
  "volume_analysis": {
    "total_volume_24h": 2500000,
    "buy_volume_24h": 1500000,
    "sell_volume_24h": 1000000,
    "volume_trend": "INCREASING"
  },
  "timestamp": "2024-01-01T10:10:00Z"
}
```

### flow_agent 输出格式
```json
{
  "market_id": "market_001",
  "timestamp": "2024-01-01T10:10:10Z",
  "flow_analysis": {
    "money_flow_score": 0.82,
    "flow_direction": "STRONG_INFLOW",
    "confidence": 0.88,
    "large_transaction_analysis": {
      "large_buy_count": 32,
      "large_sell_count": 13,
      "net_large_flow": 95000,
      "trend": "WHALES_BUYING",
      "average_size": 7500,
      "concentration": 0.65
    },
    "order_flow_analysis": {
      "bid_ask_ratio": 2.125,
      "order_imbalance": 0.36,
      "pressure": "BUYING_PRESSURE",
      "depth": 125000,
      "spread": 0.001
    },
    "smart_money_analysis": {
      "whale_activity": "HIGH",
      "institutional_bias": "BULLISH",
      "retail_vs_smart": "SMART_LEADING",
      "smart_money_score": 0.85,
      "accumulation": true
    },
    "volume_analysis": {
      "volume_trend": "INCREASING",
      "volume_quality": "HIGH",
      "breakdown": {
        "buy_percentage": 60.0,
        "sell_percentage": 40.0,
        "neutral_volume": 0.0
      },
      "anomalies": []
    },
    "risk_assessment": {
      "overall_risk": "LOW",
      "market_risk": "LOW",
      "liquidity_risk": "LOW",
      "manipulation_risk": "MEDIUM",
      "flow_stability": "STABLE",
      "max_position_size": 10000
    },
    "summary": "Strong capital inflow with smart money accumulation",
    "recommendation": "STRONG_BUY",
    "next_expected_move": {
      "direction": "UP",
      "confidence": 0.75,
      "timeframe": "SHORT_TERM",
      "magnitude": 0.08,
      "probability": 0.8
    }
  }
}
```

### pump_agent 输入格式
```json
{
  "market_id": "market_001",
  "pump_detection_data": {
    "volume_spike": 3.2,
    "buy_pressure": 0.85,
    "price_change": 0.12,
    "pump_score": 0.78,
    "is_pumping": false,
    "confidence": 0.65
  },
  "additional_metrics": {
    "volume_consistency": 0.45,
    "trade_imbalance": 0.68,
    "large_order_clustering": 0.32,
    "price_acceleration": 0.15
  },
  "timestamp": "2024-01-01T10:10:00Z"
}
```

### pump_agent 输出格式
```json
{
  "market_id": "market_001",
  "timestamp": "2024-01-01T10:10:15Z",
  "pump_analysis": {
    "pump_detected": false,
    "pump_confidence": 0.72,
    "risk_level": "MEDIUM",
    "manipulation_type": "NONE",
    "key_indicators": [
      {
        "name": "Volume Spike",
        "value": 3.2,
        "threshold": 5.0,
        "status": "WARNING",
        "weight": 0.3
      },
      {
        "name": "Buy Pressure",
        "value": 0.85,
        "threshold": 0.9,
        "status": "WARNING",
        "weight": 0.25
      }
    ],
    "time_since_start": "N/A",
    "expected_duration": "N/A",
    "recommended_action": "MONITOR_CLOSELY",
    "summary": "Elevated metrics but no clear pump signal. Monitor for further anomalies."
  }
}
```

### decision_agent 输入格式
```json
{
  "market_id": "market_001",
  "sentiment_analysis": {
    "overall_sentiment": "BULLISH",
    "sentiment_score": 0.75,
    "confidence": 0.85,
    "recommendation": "BUY"
  },
  "flow_analysis": {
    "money_flow_score": 0.82,
    "flow_direction": "STRONG_INFLOW",
    "confidence": 0.88,
    "recommendation": "STRONG_BUY"
  },
  "pump_analysis": {
    "pump_detected": false,
    "pump_confidence": 0.72,
    "risk_level": "MEDIUM",
    "recommended_action": "MONITOR_CLOSELY"
  },
  "market_context": {
    "current_price": 0.65,
    "low_24h": 0.58,
    "high_24h": 0.68,
    "liquidity_score": 0.85,
    "volatility_score": 0.35
  },
  "timestamp": "2024-01-01T10:10:20Z"
}
```

### decision_agent 输出格式（交易信号）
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
      "Bullish sentiment (score