package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"polymarket-trading/internal/agents"
)

// TradingClient 用于调用Node.js交易引擎
type TradingClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewTradingClient 创建交易客户端
func NewTradingClient(baseURL, apiKey string) *TradingClient {
	return &TradingClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SendTradingSignal 发送交易信号到Node.js引擎
func (tc *TradingClient) SendTradingSignal(ctx context.Context, signal *agents.TradingSignal) error {
	// 构建请求体
	requestBody := map[string]interface{}{
		"market_id": signal.MarketID,
		"timestamp": signal.Timestamp.Format(time.RFC3339),
		"trading_signal": map[string]interface{}{
			"signal":            signal.Signal,
			"confidence":        signal.Confidence,
			"entry_price":       signal.EntryPrice,
			"target_price":      signal.TargetPrice,
			"stop_loss":         signal.StopLoss,
			"position_size":     signal.PositionSize,
			"risk_reward_ratio": signal.RiskRewardRatio,
			"timeframe":         signal.Timeframe,
			"rationale":         signal.Rationale,
			"key_factors":       signal.KeyFactors,
			"execution_priority": signal.ExecutionPriority,
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal signal: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", 
		fmt.Sprintf("%s/api/v1/signals", tc.baseURL), 
		bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	// 添加headers
	req.Header.Set("Content-Type", "application/json")
	if tc.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tc.apiKey))
	}

	// 发送请求
	resp, err := tc.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send signal: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		var errorResp map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err == nil {
			return fmt.Errorf("server returned error: %v", errorResp)
		}
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	log.Printf("Trading signal sent successfully: %v", result)
	return nil
}

// GetTradingStatus 获取交易引擎状态
func (tc *TradingClient) GetTradingStatus(ctx context.Context) (map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", 
		fmt.Sprintf("%s/api/v1/status", tc.baseURL), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	if tc.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tc.apiKey))
	}

	resp, err := tc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get status: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var status map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("failed to decode status: %v", err)
	}

	return status, nil
}

// GetRiskReport 获取风险报告
func (tc *TradingClient) GetRiskReport(ctx context.Context) (map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", 
		fmt.Sprintf("%s/api/v1/risk-report", tc.baseURL), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	if tc.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tc.apiKey))
	}

	resp, err := tc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get risk report: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var report map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		return nil, fmt.Errorf("failed to decode report: %v", err)
	}

	return report, nil
}

// StartTradingEngine 启动Node.js交易引擎
func StartTradingEngine(ctx context.Context, tradingDir string) error {
	// 检查Node.js是否安装
	if _, err := exec.LookPath("node"); err != nil {
		return fmt.Errorf("node.js is not installed: %v", err)
	}

	// 检查npm是否安装
	if _, err := exec.LookPath("npm"); err != nil {
		return fmt.Errorf("npm is not installed: %v", err)
	}

	// 切换到交易目录
	if err := os.Chdir(tradingDir); err != nil {
		return fmt.Errorf("failed to change directory: %v", err)
	}

	// 安装依赖
	log.Println("Installing Node.js dependencies...")
	cmd := exec.CommandContext(ctx, "npm", "install")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to install dependencies: %v", err)
	}

	// 启动交易引擎
	log.Println("Starting trading engine...")
	cmd = exec.CommandContext(ctx, "npm", "start")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"PRIVATE_KEY="+os.Getenv("TRADING_PRIVATE_KEY"),
		"RPC_URL="+os.Getenv("RPC_URL"),
		"CHAIN_ID="+os.Getenv("CHAIN_ID"),
	)

	// 在goroutine中运行，以便我们可以继续执行
	go func() {
		if err := cmd.Run(); err != nil {
			log.Printf("Trading engine stopped with error: %v", err)
		}
	}()

	// 等待引擎启动
	log.Println("Waiting for trading engine to start...")
	time.Sleep(5 * time.Second)

	// 检查引擎是否健康
	client := NewTradingClient("http://localhost:3000", "")
	for i := 0; i < 10; i++ {
		status, err := client.GetTradingStatus(ctx)
		if err == nil {
			log.Printf("Trading engine started successfully: %v", status)
			return nil
		}
		
		log.Printf("Waiting for trading engine... (attempt %d/10)", i+1)
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("trading engine failed to start")
}

// 集成示例：Go Agent工作流调用交易引擎
func main() {
	// 配置
	tradingDir := filepath.Join("..", "..", "trading")
	baseURL := "http://localhost:3000"
	apiKey := os.Getenv("TRADING_API_KEY")

	ctx := context.Background()

	// 1. 启动交易引擎
	log.Println("=== Starting Trading Engine ===")
	if err := StartTradingEngine(ctx, tradingDir); err != nil {
		log.Fatalf("Failed to start trading engine: %v", err)
	}

	// 2. 创建交易客户端
	client := NewTradingClient(baseURL, apiKey)

	// 3. 检查引擎状态
	log.Println("=== Checking Engine Status ===")
	status, err := client.GetTradingStatus(ctx)
	if err != nil {
		log.Fatalf("Failed to get engine status: %v", err)
	}
	log.Printf("Engine status: %v", status)

	// 4. 获取风险报告
	log.Println("=== Getting Risk Report ===")
	riskReport, err := client.GetRiskReport(ctx)
	if err != nil {
		log.Printf("Failed to get risk report: %v", err)
	} else {
		log.Printf("Risk report: %v", riskReport)
	}

	// 5. 模拟发送交易信号
	log.Println("=== Sending Test Trading Signal ===")
	testSignal := &agents.TradingSignal{
		MarketID:        "market_001",
		Timestamp:       time.Now(),
		Signal:          "BUY",
		Confidence:      0.85,
		EntryPrice:      0.65,
		TargetPrice:     0.72,
		StopLoss:        0.61,
		PositionSize:    1000,
		RiskRewardRatio: 2.33,
		Timeframe:       "SHORT_TERM",
		Rationale:       "Strong bullish sentiment with favorable risk-reward",
		KeyFactors: []string{
			"Bullish sentiment (score: 0.75)",
			"Capital inflow (score: 0.82)",
			"No pump detection",
		},
		ExecutionPriority: "HIGH",
	}

	if err := client.SendTradingSignal(ctx, testSignal); err != nil {
		log.Printf("Failed to send trading signal: %v", err)
	} else {
		log.Println("Trading signal sent successfully")
	}

	// 6. 持续监控
	log.Println("=== Starting Monitoring ===")
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Monitoring stopped")
			return
		case <-ticker.C:
			// 定期检查状态
			status, err := client.GetTradingStatus(ctx)
			if err != nil {
				log.Printf("Error getting status: %v", err)
				continue
			}

			activeOrders, _ := status["activeOrders"].(float64)
			queuedSignals, _ := status["queuedSignals"].(float64)
			
			log.Printf("Monitoring - Active orders: %.0f, Queued signals: %.0f", 
				activeOrders, queuedSignals)

			// 定期获取风险报告
			if time.Now().Minute()%5 == 0 { // 每5分钟获取一次
				report, err := client.GetRiskReport(ctx)
				if err == nil {
					dailyPnL, _ := report["dailyPnL"].(float64)
					winRate, _ := report["winRate"].(float64)
					log.Printf("Risk Report - Daily PnL: $%.2f, Win Rate: %.1f%%", 
						dailyPnL, winRate)
				}
			}
		}
	}
}

// 从Agent工作流调用的示例函数
func ExecuteTradingSignalFromAgent(signal *agents.TradingSignal) error {
	ctx := context.Background()
	client := NewTradingClient("http://localhost:3000", os.Getenv("TRADING_API_KEY"))
	
	// 发送交易信号
	if err := client.SendTradingSignal(ctx, signal); err != nil {
		return fmt.Errorf("failed to execute trading signal: %v", err)
	}
	
	// 记录执行
	log.Printf("Trading signal executed: %s %s @ %.4f (size: %.0f)", 
		signal.MarketID, signal.Signal, signal.EntryPrice, signal.PositionSize)
	
	return nil
}

// 集成到现有的Agent工作流
func IntegrateWithAgentWorkflow(workflowManager interface{}) {
	// 这里可以添加与现有Agent工作流的集成代码
	// 例如：监听Redis频道，处理交易信号等
	
	log.Println("Trading engine integrated with agent workflow")
}