// Package market provides real-time market data streaming from Polymarket/Polygon
package market

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// MarketEvent represents a market event from Polymarket/Polygon
type MarketEvent struct {
	EventType    string    `json:"event_type"`    // "trade", "quote", "orderbook", "ticker"
	MarketID     string    `json:"market_id"`     // Polymarket market ID
	MarketTitle  string    `json:"market_title"`  // Market title/description
	Timestamp    time.Time `json:"timestamp"`     // Event timestamp
	Price        float64   `json:"price"`         // Trade price
	Size         float64   `json:"size"`          // Trade size
	Side         string    `json:"side"`          // "buy" or "sell"
	Maker        string    `json:"maker"`         // Maker address
	Taker        string    `json:"taker"`         // Taker address
	TxHash       string    `json:"tx_hash"`       // Transaction hash
	BlockNumber  uint64    `json:"block_number"`  // Block number
	Quote        Quote     `json:"quote"`         // Quote data (if event_type = "quote")
	OrderBook    OrderBook `json:"order_book"`    // Order book data (if event_type = "orderbook")
	Ticker       Ticker    `json:"ticker"`        // Ticker data (if event_type = "ticker")
}

// Quote represents a market quote
type Quote struct {
	BidPrice  float64 `json:"bid_price"`
	BidSize   float64 `json:"bid_size"`
	AskPrice  float64 `json:"ask_price"`
	AskSize   float64 `json:"ask_size"`
	MidPrice  float64 `json:"mid_price"`
	Spread    float64 `json:"spread"`
	Timestamp time.Time `json:"timestamp"`
}

// OrderBook represents the order book
type OrderBook struct {
	MarketID string      `json:"market_id"`
	Bids     []Order     `json:"bids"`
	Asks     []Order     `json:"asks"`
	Depth    int         `json:"depth"`
	Updated  time.Time   `json:"updated"`
}

// Order represents a single order
type Order struct {
	Price    float64   `json:"price"`
	Size     float64   `json:"size"`
	Side     string    `json:"side"`
	OrderID  string    `json:"order_id"`
	Maker    string    `json:"maker"`
	Created  time.Time `json:"created"`
}

// Ticker represents market ticker data
type Ticker struct {
	MarketID     string    `json:"market_id"`
	OpenPrice    float64   `json:"open_price"`
	ClosePrice   float64   `json:"close_price"`
	HighPrice    float64   `json:"high_price"`
	LowPrice     float64   `json:"low_price"`
	Volume       float64   `json:"volume"`
	VolumeUSD    float64   `json:"volume_usd"`
	TradesCount  int       `json:"trades_count"`
	Timestamp    time.Time `json:"timestamp"`
}

// MarketDataCache caches recent market data
type MarketDataCache struct {
	mu          sync.RWMutex
	events      []MarketEvent
	maxSize     int
	windowSize  time.Duration
	lastCleanup time.Time
}

// WebSocketClient handles WebSocket connections
type WebSocketClient struct {
	conn        *websocket.Conn
	url         string
	apiKey      string
	subscribed  map[string]bool
	eventChan   chan MarketEvent
	errorChan   chan error
	done        chan struct{}
	mu          sync.RWMutex
	reconnect   bool
	maxRetries  int
	retryDelay  time.Duration
}

// Config holds configuration for the market data service
type Config struct {
	WebSocketURL string        `json:"websocket_url"`
	APIKey       string        `json:"api_key"`
	CacheSize    int           `json:"cache_size"`
	CacheWindow  time.Duration `json:"cache_window"`
	MaxRetries   int           `json:"max_retries"`
	RetryDelay   time.Duration `json:"retry_delay"`
}

// NewMarketDataCache creates a new market data cache
func NewMarketDataCache(maxSize int, windowSize time.Duration) *MarketDataCache {
	return &MarketDataCache{
		events:      make([]MarketEvent, 0, maxSize),
		maxSize:     maxSize,
		windowSize:  windowSize,
		lastCleanup: time.Now(),
	}
}

// Add adds a market event to the cache
func (c *MarketDataCache) Add(event MarketEvent) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Clean old events if needed
	c.cleanup()

	// Add new event
	c.events = append(c.events, event)

	// Trim if exceeds max size
	if len(c.events) > c.maxSize {
		c.events = c.events[len(c.events)-c.maxSize:]
	}
}

// GetRecent returns recent events within the time window
func (c *MarketDataCache) GetRecent(window time.Duration) []MarketEvent {
	c.mu.RLock()
	defer c.mu.RUnlock()

	now := time.Now()
	recent := make([]MarketEvent, 0)

	for i := len(c.events) - 1; i >= 0; i-- {
		event := c.events[i]
		if now.Sub(event.Timestamp) <= window {
			recent = append(recent, event)
		} else {
			break
		}
	}

	// Reverse to get chronological order
	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}

	return recent
}

// GetLastMinute returns events from the last minute
func (c *MarketDataCache) GetLastMinute() []MarketEvent {
	return c.GetRecent(time.Minute)
}

// GetEventsByMarket returns events for a specific market
func (c *MarketDataCache) GetEventsByMarket(marketID string, limit int) []MarketEvent {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]MarketEvent, 0)
	count := 0

	for i := len(c.events) - 1; i >= 0 && count < limit; i-- {
		event := c.events[i]
		if event.MarketID == marketID {
			result = append(result, event)
			count++
		}
	}

	// Reverse to get chronological order
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return result
}

// cleanup removes old events
func (c *MarketDataCache) cleanup() {
	now := time.Now()
	if now.Sub(c.lastCleanup) < time.Minute {
		return
	}

	c.lastCleanup = now
	cutoff := now.Add(-c.windowSize)

	// Find first event within window
	start := 0
	for i, event := range c.events {
		if event.Timestamp.After(cutoff) {
			start = i
			break
		}
	}

	// Keep only events within window
	c.events = c.events[start:]
}

// NewWebSocketClient creates a new WebSocket client
func NewWebSocketClient(config Config) *WebSocketClient {
	return &WebSocketClient{
		url:        config.WebSocketURL,
		apiKey:     config.APIKey,
		subscribed: make(map[string]bool),
		eventChan:  make(chan MarketEvent, 1000),
		errorChan:  make(chan error, 10),
		done:       make(chan struct{}),
		reconnect:  true,
		maxRetries: config.MaxRetries,
		retryDelay: config.RetryDelay,
	}
}

// Connect establishes WebSocket connection
func (c *WebSocketClient) Connect() error {
	headers := make(map[string][]string)
	if c.apiKey != "" {
		headers["Authorization"] = []string{fmt.Sprintf("Bearer %s", c.apiKey)}
	}

	dialer := websocket.DefaultDialer
	conn, _, err := dialer.Dial(c.url, headers)
	if err != nil {
		return fmt.Errorf("failed to connect to WebSocket: %v", err)
	}

	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()

	log.Printf("Connected to WebSocket: %s", c.url)
	return nil
}

// Subscribe subscribes to market events
func (c *WebSocketClient) Subscribe(marketIDs []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	subscription := map[string]interface{}{
		"action":   "subscribe",
		"markets":  marketIDs,
		"channels": []string{"trades", "quotes", "orderbook", "ticker"},
	}

	if err := c.conn.WriteJSON(subscription); err != nil {
		return fmt.Errorf("failed to subscribe: %v", err)
	}

	for _, marketID := range marketIDs {
		c.subscribed[marketID] = true
	}

	log.Printf("Subscribed to markets: %v", marketIDs)
	return nil
}

// Unsubscribe unsubscribes from market events
func (c *WebSocketClient) Unsubscribe(marketIDs []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	unsubscription := map[string]interface{}{
		"action":  "unsubscribe",
		"markets": marketIDs,
	}

	if err := c.conn.WriteJSON(unsubscription); err != nil {
		return fmt.Errorf("failed to unsubscribe: %v", err)
	}

	for _, marketID := range marketIDs {
		delete(c.subscribed, marketID)
	}

	log.Printf("Unsubscribed from markets: %v", marketIDs)
	return nil
}

// Start starts reading messages from WebSocket
func (c *WebSocketClient) Start(ctx context.Context) {
	go c.readMessages(ctx)
	go c.handleReconnection(ctx)
}

// readMessages reads messages from WebSocket
func (c *WebSocketClient) readMessages(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.done:
			return
		default:
			c.mu.RLock()
			conn := c.conn
			c.mu.RUnlock()

			if conn == nil {
				time.Sleep(100 * time.Millisecond)
				continue
			}

			_, message, err := conn.ReadMessage()
			if err != nil {
				c.errorChan <- fmt.Errorf("failed to read message: %v", err)
				c.reconnect = true
				return
			}

			event, err := c.parseMessage(message)
			if err != nil {
				c.errorChan <- fmt.Errorf("failed to parse message: %v", err)
				continue
			}

			select {
			case c.eventChan <- *event:
				// Event sent successfully
			default:
				log.Printf("Event channel full, dropping event")
			}
		}
	}
}

// parseMessage parses WebSocket message into MarketEvent
func (c *WebSocketClient) parseMessage(message []byte) (*MarketEvent, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(message, &raw); err != nil {
		return nil, err
	}

	eventType, _ := raw["type"].(string)
	marketID, _ := raw["market_id"].(string)
	marketTitle, _ := raw["market_title"].(string)

	event := &MarketEvent{
		EventType:   eventType,
		MarketID:    marketID,
		MarketTitle: marketTitle,
		Timestamp:   time.Now(),
	}

	switch eventType {
	case "trade":
		if price, ok := raw["price"].(float64); ok {
			event.Price = price
		}
		if size, ok := raw["size"].(float64); ok {
			event.Size = size
		}
		if side, ok := raw["side"].(string); ok {
			event.Side = side
		}
		if maker, ok := raw["maker"].(string); ok {
			event.Maker = maker
		}
		if taker, ok := raw["taker"].(string); ok {
			event.Taker = taker
		}
		if txHash, ok := raw["tx_hash"].(string); ok {
			event.TxHash = txHash
		}
		if blockNum, ok := raw["block_number"].(float64); ok {
			event.BlockNumber = uint64(blockNum)
		}

	case "quote":
		var quote Quote
		if bidPrice, ok := raw["bid_price"].(float64); ok {
			quote.BidPrice = bidPrice
		}
		if bidSize, ok := raw["bid_size"].(float64); ok {
			quote.BidSize = bidSize
		}
		if askPrice, ok := raw["ask_price"].(float64); ok {
			quote.AskPrice = askPrice
		}
		if askSize, ok := raw["ask_size"].(float64); ok {
			quote.AskSize = askSize
		}
		quote.MidPrice = (quote.BidPrice + quote.AskPrice) / 2
		quote.Spread = quote.AskPrice - quote.BidPrice
		quote.Timestamp = time.Now()
		event.Quote = quote

	case "orderbook":
		var orderBook OrderBook
		orderBook.MarketID = marketID
		orderBook.Updated = time.Now()

		if bids, ok := raw["bids"].([]interface{}); ok {
			for _, bid := range bids {
				if b, ok := bid.(map[string]interface{}); ok {
					order := Order{
						Side: "buy",
					}
					if price, ok := b["price"].(float64); ok {
						order.Price = price
					}
					if size, ok := b["size"].(float64); ok {
						order.Size = size
					}
					if orderID, ok := b["order_id"].(string); ok {
						order.OrderID = orderID
					}
					if maker, ok := b["maker"].(string); ok {
						order.Maker = maker
					}
					order.Created = time.Now()
					orderBook.Bids = append(orderBook.Bids, order)
				}
			}
		}

		if asks, ok := raw["asks"].([]interface{}); ok {
			for _, ask := range asks {
				if a, ok := ask.(map[string]interface{}); ok {
					order := Order{
						Side: "sell",
					}
					if price, ok := a["price"].(float64); ok {
						order.Price = price
					}
					if size, ok := a["size"].(float64); ok {
						order.Size = size
					}
					if orderID, ok := a["order_id"].(string); ok {
						order.OrderID = orderID
					}
					if maker, ok := a["maker"].(string); ok {
						order.Maker = maker
					}
					order.Created = time.Now()
					orderBook.Asks = append(orderBook.Asks, order)
				}
			}
		}

		orderBook.Depth = len(orderBook.Bids) + len(orderBook.Asks)
		event.OrderBook = orderBook

	case "ticker":
		var ticker Ticker
		ticker.MarketID = marketID
		if open, ok := raw["open"].(float64); ok {
			ticker.OpenPrice = open
		}
		if close, ok := raw["close"].(float64); ok {
			ticker.ClosePrice = close
		}
		if high, ok := raw["high"].(float64); ok {
			ticker.HighPrice = high
		}
		if low, ok := raw["low"].(float64); ok {
			ticker.LowPrice = low
		}
		if volume, ok := raw["volume"].(float64); ok {
			ticker.Volume = volume
		}
		if volumeUSD, ok := raw["volume_usd"].(float64); ok {
			ticker.VolumeUSD = volumeUSD
		}
		if tradesCount, ok := raw["trades_count"].(float64); ok {
			ticker.TradesCount = int(tradesCount)
		}
		ticker.Timestamp = time.Now()
		event.Ticker = ticker
	}

	return event, nil
}

// handleReconnection handles automatic reconnection
func (c *WebSocketClient) handleReconnection(ctx context.Context) {
	retryCount := 0

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.done:
			return
		default:
			if c.reconnect && retryCount < c.maxRetries {
				c.mu.Lock()
				if c.conn != nil {
					c.conn.Close()
					c.conn = nil
				}
				c.mu.Unlock()

				log.Printf("Attempting to reconnect (attempt %d/%d)", retryCount+1, c.maxRetries)

				if err := c.Connect(); err != nil {
					log.Printf("Reconnection failed: %v", err)
					retryCount++
					time.Sleep(c.retryDelay * time.Duration(retryCount))
					continue
				}

				// Resubscribe to previously subscribed markets
				c.mu.RLock()
				marketIDs := make([]string, 0, len(c.subscribed))
				for marketID := range c.subscribed {
					marketIDs = append(marketIDs, marketID)
				}
				c.mu.RUnlock()

				if len(marketIDs) > 0 {
					if err := c.Subscribe(marketIDs); err != nil {
						log.Printf("Failed to resubscribe: %v", err)
					}
				}

				c.reconnect = false
				retryCount = 0
				go c.readMessages(ctx)
			}

			time.Sleep(1 * time.Second)
		}
	}
}

// GetEventChannel returns the event channel
func (c *WebSocketClient) GetEventChannel() <-chan MarketEvent {
	return c.eventChan
}

// GetErrorChannel returns the error channel
func (c *WebSocketClient) GetErrorChannel() <-chan error {
	return c.errorChan
}

// Close closes the WebSocket connection
func (c *WebSocketClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	close(c.done)
	c.reconnect = false

	if c.conn != nil {
		return c.conn.Close()
	}

	return nil
}

// IsConnected returns true if connected
func (c *WebSocketClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.conn != nil
}

// GetSubscribedMarkets returns list of subscribed markets
func (c *WebSocketClient) GetSubscribedMarkets() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	markets := make([]string, 0, len(c.subscribed))
	for marketID := range c.subscribed {
		markets = append(markets, marketID)
	}

	return markets
}

// SendPing sends a ping message to keep connection alive
func (c *WebSocketClient) SendPing() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	return c.conn.WriteMessage(websocket.PingMessage, []byte("ping"))
}

// SetReconnect enables or disables automatic reconnection
func (c *WebSocketClient) SetReconnect(enabled bool) {
	c.reconnect = enabled
}

// SetMaxRetries sets maximum reconnection retries
func (c *WebSocketClient) SetMaxRetries(maxRetries int) {
	c.maxRetries = maxRetries
}

// SetRetryDelay sets delay between reconnection attempts
func (c *WebSocketClient) SetRetryDelay(delay time.Duration) {
	c.retryDelay = delay
}