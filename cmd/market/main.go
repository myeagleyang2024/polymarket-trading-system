package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"polymarket-trading/internal/market"
)

var (
	configFile = flag.String("config", "config/market.yaml", "Configuration file")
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

	// Create market service
	service := market.NewMarketService(config)

	// Add processors
	service.AddProcessor(&TradeLogger{})
	service.AddProcessor(&MarketAnalyzer{})
	service.AddProcessor(&RiskMonitor{})

	// Start service
	if err := service.Start(); err != nil {
		log.Fatalf("Failed to start market service: %v", err)
	}

	log.Println("Market service started")

	// Subscribe to markets
	if err := service.Subscribe(config.Markets); err != nil {
		log.Fatalf("Failed to subscribe to markets: %v", err)
	}

	log.Printf("Subscribed to %d markets", len(config.Markets))

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Print stats periodically
	statsTicker := time.NewTicker(30 * time.Second)
	defer statsTicker.Stop()

	// Main loop
	for {
		select {
		case <-sigChan:
			log.Println("Shutdown signal received")
			if err := service.Stop(); err != nil {
				log.Printf("Error stopping service: %v", err)
			}
			log.Println("Market service stopped")
			return

		case <-statsTicker.C:
			stats := service.GetCacheStats()
			log.Printf("Market stats: total_events=%d, connected=%v",
				stats["total_events"], stats["connected"])

			// Print last minute events
			lastMinute := service.GetLastMinuteEvents()
			if len(lastMinute) > 0 {
				log.Printf("Last minute: %d events", len(lastMinute))
				for _, event := range lastMinute {
					if event.EventType == "trade" {
						log.Printf("  Trade: %s %s %.4f @ %.4f",
							event.MarketID, event.Side, event.Size, event.Price)
					}
				}
			}
		}
	}
}

// TradeLogger logs trade events
type TradeLogger struct{}

func (t *TradeLogger) Process(event market.MarketEvent) error {
	if event.EventType == "trade" {
		log.Printf("[TRADE] %s %s %.4f @ %.4f (tx: %s)",
			event.MarketID, event.Side, event.Size, event.Price, event.TxHash[:8])
	}
	return nil
}

func (t *TradeLogger) Name() string {
	return "trade_logger"
}

// MarketAnalyzer analyzes market events
type MarketAnalyzer struct {
	tradeCounts map[string]int
	lastPrices  map[string]float64
}

func (m *MarketAnalyzer) Process(event market.MarketEvent) error {
	if m.tradeCounts == nil {
		m.tradeCounts = make(map[string]int)
		m.lastPrices = make(map[string]float64)
	}

	switch event.EventType {
	case "trade":
		m.tradeCounts[event.MarketID]++
		lastPrice := m.lastPrices[event.MarketID]

		if lastPrice > 0 {
			change := ((event.Price - lastPrice) / lastPrice) * 100
			if change > 1.0 {
				log.Printf("[ANALYZER] %s price increased %.2f%% to %.4f",
					event.MarketID, change, event.Price)
			} else if change < -1.0 {
				log.Printf("[ANALYZER] %s price decreased %.2f%% to %.4f",
					event.MarketID, change, event.Price)
			}
		}

		m.lastPrices[event.MarketID] = event.Price

		// Check for high volume trades
		if event.Size > 1000 {
			log.Printf("[ANALYZER] Large trade on %s: %.0f @ %.4f",
				event.MarketID, event.Size, event.Price)
		}

	case "quote":
		spread := event.Quote.AskPrice - event.Quote.BidPrice
		spreadPercent := (spread / event.Quote.MidPrice) * 100
		if spreadPercent > 0.5 {
			log.Printf("[ANALYZER] Wide spread on %s: %.2f%% (%.4f-%.4f)",
				event.MarketID, spreadPercent, event.Quote.BidPrice, event.Quote.AskPrice)
		}
	}

	return nil
}

func (m *MarketAnalyzer) Name() string {
	return "market_analyzer"
}

// RiskMonitor monitors for risk events
type RiskMonitor struct {
	lastAlerts map[string]time.Time
}

func (r *RiskMonitor) Process(event market.MarketEvent) error {
	if r.lastAlerts == nil {
		r.lastAlerts = make(map[string]time.Time)
	}

	switch event.EventType {
	case "trade":
		// Check for rapid trading
		lastAlert, ok := r.lastAlerts[event.MarketID]
		if ok && time.Since(lastAlert) < 10*time.Second {
			// Already alerted recently
			return nil
		}

		// Check for large price movements
		if event.Price > 1000 || event.Price < 0.01 {
			log.Printf("[RISK] Extreme price on %s: %.4f", event.MarketID, event.Price)
			r.lastAlerts[event.MarketID] = time.Now()
		}

		// Check for large trades
		if event.Size > 10000 {
			log.Printf("[RISK] Very large trade on %s: %.0f", event.MarketID, event.Size)
			r.lastAlerts[event.MarketID] = time.Now()
		}
	}

	return nil
}

func (r *RiskMonitor) Name() string {
	return "risk_monitor"
}

// Config represents the market service configuration
type Config struct {
	WebSocketURL string        `yaml:"websocket_url"`
	APIKey       string        `yaml:"api_key"`
	CacheSize    int           `yaml:"cache_size"`
	CacheWindow  time.Duration `yaml:"cache_window"`
	MaxRetries   int           `yaml:"max_retries"`
	RetryDelay   time.Duration `yaml:"retry_delay"`
	Markets      []string      `yaml:"markets"`
}

// loadConfig loads configuration from file
func loadConfig(filename string) (market.Config, error) {
	// Default configuration
	config := market.Config{
		WebSocketURL: "wss://polymarket.com/ws",
		APIKey:       "",
		CacheSize:    10000,
		CacheWindow:  5 * time.Minute,
		MaxRetries:   10,
		RetryDelay:   5 * time.Second,
	}

	// In a real implementation, you would load from YAML/JSON file
	// For now, we'll use defaults and environment variables

	if url := os.Getenv("POLYMARKET_WS_URL"); url != "" {
		config.WebSocketURL = url
	}

	if apiKey := os.Getenv("POLYMARKET_API_KEY"); apiKey != "" {
		config.APIKey = apiKey
	}

	// Example markets
	config.Markets = []string{
		"market_001",
		"market_002",
		"market_003",
		"market_004",
		"market_005",
	}

	return config, nil
}

// MockWebSocketClient for testing without real WebSocket connection
type MockWebSocketClient struct {
	eventChan chan market.MarketEvent
	errorChan chan error
	done      chan struct{}
}

func NewMockWebSocketClient() *MockWebSocketClient {
	return &MockWebSocketClient{
		eventChan: make(chan market.MarketEvent, 100),
		errorChan: make(chan error, 10),
		done:      make(chan struct{}),
	}
}

func (m *MockWebSocketClient) Start(ctx context.Context) {
	go m.generateMockData(ctx)
}

func (m *MockWebSocketClient) generateMockData(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	markets := []string{
		"market_001",
		"market_002",
		"market_003",
	}
	prices := map[string]float64{
		"market_001": 0.5,
		"market_002": 0.3,
		"market_003": 0.7,
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.done:
			return
		case <-ticker.C:
			for _, marketID := range markets {
				// Generate random price movement
				price := prices[marketID]
				change := (randFloat() - 0.5) * 0.01 // ±0.5%
				price += price * change
				if price < 0 {
					price = 0.01
				}
				if price > 1 {
					price = 0.99
				}
				prices[marketID] = price

				// Create mock trade event
				event := market.MarketEvent{
					EventType:   "trade",
					MarketID:    marketID,
					MarketTitle: fmt.Sprintf("Market %s", marketID),
					Timestamp:   time.Now(),
					Price:       price,
					Size:        randFloat() * 100,
					Side:        []string{"buy", "sell"}[randInt()%2],
					Maker:       fmt.Sprintf("0x%x", randInt()),
					Taker:       fmt.Sprintf("0x%x", randInt()),
					TxHash:      fmt.Sprintf("0x%x", randInt()),
					BlockNumber: uint64(randInt()),
				}

				select {
				case m.eventChan <- event:
				default:
					// Channel full, drop event
				}
			}
		}
	}
}

func (m *MockWebSocketClient) GetEventChannel() <-chan market.MarketEvent {
	return m.eventChan
}

func (m *MockWebSocketClient) GetErrorChannel() <-chan error {
	return m.errorChan
}

func (m *MockWebSocketClient) Close() error {
	close(m.done)
	return nil
}

// Helper functions for mock data
func randFloat() float64 {
	return float64(randInt()%1000) / 1000.0
}

func randInt() int {
	return int(time.Now().UnixNano() % 1000000)
}