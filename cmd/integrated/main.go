	req, err := http.NewRequestWithContext(ctx, "POST", 
		fmt.Sprintf("%s/api/v1/signals", tc.baseURL), 
		bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if tc.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tc.apiKey))
	}

	resp, err := tc.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send signal: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	return nil
}

func main() {
	// 加载配置
	config := loadConfig()

	// 创建交易系统
	system, err := NewTradingSystem(&config)
	if err != nil {
		log.Fatalf("Failed to create trading system: %v", err)
	}

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动系统
	go func() {
		if err := system.Start(); err != nil {
			log.Fatalf("Trading system error: %v", err)
		}
	}()

	// 等待停止信号
	<-sigChan
	log.Println("Received shutdown signal")

	// 停止系统
	system.Stop()
	log.Println("Trading system shutdown complete")
}

// loadConfig 加载配置
func loadConfig() Config {
	// 默认配置
	config := Config{
		Market: struct {
			WebSocketURL   string   `yaml:"websocket_url" json:"websocket_url"`
			Markets        []string `yaml:"markets" json:"markets"`
			UpdateInterval int      `yaml:"update_interval" json:"update_interval"`
		}{
			WebSocketURL:   "wss://gamma-api.polymarket.com/ws",
			Markets:        []string{"market_001", "market_002"},
			UpdateInterval: 1000,
		},
		PumpDetection: struct {
			Enabled               bool    `yaml:"enabled" json:"enabled"`
			VolumeSpikeThreshold  float64 `yaml:"volume_spike_threshold" json:"volume_spike_threshold"`
			BuyPressureThreshold  float64 `yaml:"buy_pressure_threshold" json:"buy_pressure_threshold"`
			PumpScoreThreshold    float64 `yaml:"pump_score_threshold" json:"pump_score_threshold"`
			ConfidenceThreshold   float64 `yaml:"confidence_threshold" json:"confidence_threshold"`
		}{
			Enabled:               true,
			VolumeSpikeThreshold:  3.0,
			BuyPressureThreshold:  0.8,
			PumpScoreThreshold:    0.8,
			ConfidenceThreshold:   0.6,
		},
		Agents: struct {
			Enabled      bool    `yaml:"enabled" json:"enabled"`
			OpenClawURL  string  `yaml:"openclaw_url" json:"openclaw_url"`
			APIKey       string  `yaml:"api_key" json:"api_key"`
			MinConfidence float64 `yaml:"min_confidence" json:"min_confidence"`
		}{
			Enabled:      true,
			OpenClawURL:  "http://localhost:8080",
			APIKey:       "",
			MinConfidence: 0.7,
		},
		Trading: struct {
			Enabled         bool    `yaml:"enabled" json:"enabled"`
			EngineURL       string  `yaml:"engine_url" json:"engine_url"`
			APIKey          string  `yaml:"api_key" json:"api_key"`
			MinRiskReward   float64 `yaml:"min_risk_reward" json:"min_risk_reward"`
			MaxPositionSize float64 `yaml:"max_position_size" json:"max_position_size"`
		}{
			Enabled:         true,
			EngineURL:       "http://localhost:3000",
			APIKey:          "",
			MinRiskReward:   1.5,
			MaxPositionSize: 10000,
		},
		System: struct {
			LogLevel      string `yaml:"log_level" json:"log_level"`
			DataDir       string `yaml:"data_dir" json:"data_dir"`
			HTTPPort      int    `yaml:"http_port" json:"http_port"`
			MaxConcurrent int    `yaml:"max_concurrent" json:"max_concurrent"`
		}{
			LogLevel:      "info",
			DataDir:       "./data",
			HTTPPort:      8081,
			MaxConcurrent: 10,
		},
	}

	// 尝试从配置文件加载
	configFile := "config.yaml"
	if _, err := os.Stat(configFile); err == nil {
		data, err := os.ReadFile(configFile)
		if err == nil {
			if err := yaml.Unmarshal(data, &config); err != nil {
				log.Printf("Failed to parse config file: %v", err)
			}
		}
	}

	// 从环境变量覆盖
	if url := os.Getenv("MARKET_WS_URL"); url != "" {
		config.Market.WebSocketURL = url
	}
	if key := os.Getenv("OPENCLAW_API_KEY"); key != "" {
		config.Agents.APIKey = key
	}
	if key := os.Getenv("TRADING_API_KEY"); key != "" {
		config.Trading.APIKey = key
	}

	return config
}

// yaml 包导入
import "gopkg.in/yaml.v3"