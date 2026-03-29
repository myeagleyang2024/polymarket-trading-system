// Package market provides pump detection algorithms for market manipulation detection
package market

import (
	"container/list"
	"math"
	"sync"
	"time"
)

// PumpDetector detects pump-and-dump patterns in real-time market data
type PumpDetector struct {
	mu sync.RWMutex

	// Configuration
	windowSize      time.Duration // Time window for analysis (e.g., 60 seconds)
	updateInterval  time.Duration // Update interval for calculations
	volumeThreshold float64       // Minimum volume threshold for detection
	priceThreshold  float64       // Minimum price change threshold

	// Data storage
	priceHistory    *list.List // List of PricePoint
	volumeHistory   *list.List // List of VolumePoint
	tradeHistory    *list.List // List of TradePoint

	// Statistics
	stats PumpStats

	// State
	isRunning bool
	stopChan  chan struct{}
}

// PricePoint represents a price observation
type PricePoint struct {
	Timestamp time.Time
	Price     float64
}

// VolumePoint represents a volume observation
type VolumePoint struct {
	Timestamp time.Time
	Volume    float64
	BuyVolume float64 // Volume from buy trades
	SellVolume float64 // Volume from sell trades
}

// TradePoint represents a trade observation
type TradePoint struct {
	Timestamp time.Time
	Price     float64
	Volume    float64
	Side      string // "buy" or "sell"
}

// PumpStats contains pump detection statistics
type PumpStats struct {
	CurrentPrice      float64
	AveragePrice      float64
	PriceChange       float64 // Percentage change
	CurrentVolume     float64
	AverageVolume     float64
	VolumeSpike       float64 // Current volume / average volume
	BuyVolume         float64
	SellVolume        float64
	TotalVolume       float64
	BuyPressure       float64 // Buy volume / total volume
	PumpScore         float64 // 0.0 to 1.0
	IsPumping         bool
	Confidence        float64 // Confidence level (0.0 to 1.0)
	LastUpdate        time.Time
	WindowSize        time.Duration
	DataPoints        int
}

// PumpConfig holds configuration for pump detection
type PumpConfig struct {
	WindowSize       time.Duration `json:"window_size"`       // Analysis window (e.g., 60s)
	UpdateInterval   time.Duration `json:"update_interval"`   // How often to update (e.g., 1s)
	VolumeThreshold  float64       `json:"volume_threshold"`  // Min volume for detection
	PriceThreshold   float64       `json:"price_threshold"`   // Min price change for detection
	VolumeSpikeMin   float64       `json:"volume_spike_min"`  // Min volume spike ratio
	BuyPressureMin   float64       `json:"buy_pressure_min"`  // Min buy pressure ratio
	ScoreThreshold   float64       `json:"score_threshold"`   // Pump score threshold
	ConfidenceMin    float64       `json:"confidence_min"`    // Min confidence for detection
}

// DefaultConfig returns default pump detection configuration
func DefaultConfig() PumpConfig {
	return PumpConfig{
		WindowSize:      60 * time.Second,
		UpdateInterval:  1 * time.Second,
		VolumeThreshold: 100.0,      // Minimum volume
		PriceThreshold:  0.01,       // 1% minimum price change
		VolumeSpikeMin:  2.0,        // 2x volume spike
		BuyPressureMin:  0.7,        // 70% buy pressure
		ScoreThreshold:  0.8,        // 80% pump score
		ConfidenceMin:   0.6,        // 60% confidence
	}
}

// NewPumpDetector creates a new pump detector
func NewPumpDetector(config PumpConfig) *PumpDetector {
	return &PumpDetector{
		windowSize:      config.WindowSize,
		updateInterval:  config.UpdateInterval,
		volumeThreshold: config.VolumeThreshold,
		priceThreshold:  config.PriceThreshold,
		priceHistory:    list.New(),
		volumeHistory:   list.New(),
		tradeHistory:    list.New(),
		stats: PumpStats{
			WindowSize: config.WindowSize,
		},
		stopChan: make(chan struct{}),
	}
}

// AddPrice adds a price observation
func (pd *PumpDetector) AddPrice(price float64, timestamp time.Time) {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	// Add to price history
	pd.priceHistory.PushBack(PricePoint{
		Timestamp: timestamp,
		Price:     price,
	})

	// Clean old data
	pd.cleanOldData(timestamp)

	// Update current price
	pd.stats.CurrentPrice = price
	pd.stats.LastUpdate = timestamp
}

// AddVolume adds a volume observation
func (pd *PumpDetector) AddVolume(volume, buyVolume, sellVolume float64, timestamp time.Time) {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	// Add to volume history
	pd.volumeHistory.PushBack(VolumePoint{
		Timestamp: timestamp,
		Volume:    volume,
		BuyVolume: buyVolume,
		SellVolume: sellVolume,
	})

	// Clean old data
	pd.cleanOldData(timestamp)

	// Update current volume
	pd.stats.CurrentVolume = volume
	pd.stats.BuyVolume = buyVolume
	pd.stats.SellVolume = sellVolume
	pd.stats.TotalVolume = buyVolume + sellVolume
	pd.stats.LastUpdate = timestamp
}

// AddTrade adds a trade observation
func (pd *PumpDetector) AddTrade(price, volume float64, side string, timestamp time.Time) {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	// Add to trade history
	pd.tradeHistory.PushBack(TradePoint{
		Timestamp: timestamp,
		Price:     price,
		Volume:    volume,
		Side:      side,
	})

	// Clean old data
	pd.cleanOldData(timestamp)
	pd.stats.LastUpdate = timestamp
}

// cleanOldData removes data older than the window size
func (pd *PumpDetector) cleanOldData(currentTime time.Time) {
	cutoff := currentTime.Add(-pd.windowSize)

	// Clean price history
	for e := pd.priceHistory.Front(); e != nil; {
		next := e.Next()
		point := e.Value.(PricePoint)
		if point.Timestamp.Before(cutoff) {
			pd.priceHistory.Remove(e)
		}
		e = next
	}

	// Clean volume history
	for e := pd.volumeHistory.Front(); e != nil; {
		next := e.Next()
		point := e.Value.(VolumePoint)
		if point.Timestamp.Before(cutoff) {
			pd.volumeHistory.Remove(e)
		}
		e = next
	}

	// Clean trade history
	for e := pd.tradeHistory.Front(); e != nil; {
		next := e.Next()
		point := e.Value.(TradePoint)
		if point.Timestamp.Before(cutoff) {
			pd.tradeHistory.Remove(e)
		}
		e = next
	}
}

// CalculateMetrics calculates all pump detection metrics
func (pd *PumpDetector) CalculateMetrics() PumpStats {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	now := time.Now()
	pd.cleanOldData(now)

	// Calculate basic statistics
	pd.calculatePriceMetrics()
	pd.calculateVolumeMetrics()
	pd.calculateTradeMetrics()

	// Calculate pump score
	pd.calculatePumpScore()

	// Update data points count
	pd.stats.DataPoints = pd.priceHistory.Len()

	return pd.stats
}

// calculatePriceMetrics calculates price-related metrics
func (pd *PumpDetector) calculatePriceMetrics() {
	if pd.priceHistory.Len() == 0 {
		pd.stats.AveragePrice = 0
		pd.stats.PriceChange = 0
		return
	}

	// Calculate average price
	var sum float64
	var count int
	var minPrice, maxPrice float64
	var firstPrice, lastPrice float64

	for e := pd.priceHistory.Front(); e != nil; e = e.Next() {
		point := e.Value.(PricePoint)
		sum += point.Price
		count++

		if count == 1 {
			minPrice = point.Price
			maxPrice = point.Price
			firstPrice = point.Price
		} else {
			if point.Price < minPrice {
				minPrice = point.Price
			}
			if point.Price > maxPrice {
				maxPrice = point.Price
			}
		}

		lastPrice = point.Price
	}

	pd.stats.AveragePrice = sum / float64(count)

	// Calculate price change percentage
	if firstPrice > 0 {
		priceChange := (lastPrice - firstPrice) / firstPrice
		pd.stats.PriceChange = priceChange
	} else {
		pd.stats.PriceChange = 0
	}
}

// calculateVolumeMetrics calculates volume-related metrics
func (pd *PumpDetector) calculateVolumeMetrics() {
	if pd.volumeHistory.Len() == 0 {
		pd.stats.AverageVolume = 0
		pd.stats.VolumeSpike = 0
		pd.stats.BuyPressure = 0
		return
	}

	// Calculate average volume
	var totalVolume float64
	var totalBuyVolume float64
	var totalSellVolume float64
	var count int

	for e := pd.volumeHistory.Front(); e != nil; e = e.Next() {
		point := e.Value.(VolumePoint)
		totalVolume += point.Volume
		totalBuyVolume += point.BuyVolume
		totalSellVolume += point.SellVolume
		count++
	}

	avgVolume := totalVolume / float64(count)
	pd.stats.AverageVolume = avgVolume

	// Calculate volume spike (current volume / average volume)
	if avgVolume > 0 {
		pd.stats.VolumeSpike = pd.stats.CurrentVolume / avgVolume
	} else {
		pd.stats.VolumeSpike = 0
	}

	// Calculate buy pressure (buy volume / total volume)
	totalTradeVolume := totalBuyVolume + totalSellVolume
	if totalTradeVolume > 0 {
		pd.stats.BuyPressure = totalBuyVolume / totalTradeVolume
	} else {
		pd.stats.BuyPressure = 0
	}
}

// calculateTradeMetrics calculates trade-related metrics
func (pd *PumpDetector) calculateTradeMetrics() {
	if pd.tradeHistory.Len() == 0 {
		return
	}

	// Calculate trade statistics
	var buyCount, sellCount int
	var buyVolume, sellVolume float64
	var tradePrices []float64

	for e := pd.tradeHistory.Front(); e != nil; e = e.Next() {
		trade := e.Value.(TradePoint)
		tradePrices = append(tradePrices, trade.Price)

		if trade.Side == "buy" {
			buyCount++
			buyVolume += trade.Volume
		} else {
			sellCount++
			sellVolume += trade.Volume
		}
	}

	// Calculate trade imbalance
	totalTrades := buyCount + sellCount
	if totalTrades > 0 {
		_ = float64(buyCount) / float64(totalTrades) // buyRatio can be used for additional metrics
	}
}

// calculatePumpScore calculates the overall pump score
func (pd *PumpDetector) calculatePumpScore() {
	// 1. Volume Spike Score (0-1)
	volumeSpikeScore := pd.calculateVolumeSpikeScore()

	// 2. Buy Pressure Score (0-1)
	buyPressureScore := pd.calculateBuyPressureScore()

	// 3. Price Change Score (0-1)
	priceChangeScore := pd.calculatePriceChangeScore()

	// 4. Trade Imbalance Score (0-1)
	tradeImbalanceScore := pd.calculateTradeImbalanceScore()

	// 5. Volume Consistency Score (0-1)
	volumeConsistencyScore := pd.calculateVolumeConsistencyScore()

	// Weighted average calculation
	weights := map[string]float64{
		"volume_spike":       0.30, // 30% weight
		"buy_pressure":       0.25, // 25% weight
		"price_change":       0.20, // 20% weight
		"trade_imbalance":    0.15, // 15% weight
		"volume_consistency": 0.10, // 10% weight
	}

	totalWeight := 0.0
	weightedSum := 0.0

	weightedSum += volumeSpikeScore * weights["volume_spike"]
	totalWeight += weights["volume_spike"]

	weightedSum += buyPressureScore * weights["buy_pressure"]
	totalWeight += weights["buy_pressure"]

	weightedSum += priceChangeScore * weights["price_change"]
	totalWeight += weights["price_change"]

	weightedSum += tradeImbalanceScore * weights["trade_imbalance"]
	totalWeight += weights["trade_imbalance"]

	weightedSum += volumeConsistencyScore * weights["volume_consistency"]
	totalWeight += weights["volume_consistency"]

	// Calculate final pump score
	if totalWeight > 0 {
		pd.stats.PumpScore = weightedSum / totalWeight
	} else {
		pd.stats.PumpScore = 0
	}

	// Calculate confidence based on data quality
	pd.stats.Confidence = pd.calculateConfidence()

	// Determine if pumping is detected
	pd.stats.IsPumping = pd.stats.PumpScore >= 0.8 && pd.stats.Confidence >= 0.6
}

// calculateVolumeSpikeScore calculates score for volume spike
func (pd *PumpDetector) calculateVolumeSpikeScore() float64 {
	// Volume spike ratio: current volume / average volume
	// Higher ratio = higher score
	volumeSpike := pd.stats.VolumeSpike

	if volumeSpike < 1.0 {
		return 0.0
	} else if volumeSpike >= 5.0 {
		return 1.0
	} else {
		// Linear interpolation between 1x and 5x
		return (volumeSpike - 1.0) / 4.0
	}
}

// calculateBuyPressureScore calculates score for buy pressure
func (pd *PumpDetector) calculateBuyPressureScore() float64 {
	// Buy pressure: buy volume / total volume
	// Higher ratio = higher score
	buyPressure := pd.stats.BuyPressure

	if buyPressure < 0.5 {
		return 0.0
	} else if buyPressure >= 0.9 {
		return 1.0
	} else {
		// Linear interpolation between 0.5 and 0.9
		return (buyPressure - 0.5) / 0.4
	}
}

// calculatePriceChangeScore calculates score for price change
func (pd *PumpDetector) calculatePriceChangeScore() float64 {
	// Price change percentage
	// Higher positive change = higher score
	priceChange := pd.stats.PriceChange

	if priceChange < 0.01 { // Less than 1%
		return 0.0
	} else if priceChange >= 0.10 { // 10% or more
		return 1.0
	} else {
		// Linear interpolation between 1% and 10%
		return (priceChange - 0.01) / 0.09
	}
}

// calculateTradeImbalanceScore calculates score for trade imbalance
func (pd *PumpDetector) calculateTradeImbalanceScore() float64 {
	if pd.tradeHistory.Len() == 0 {
		return 0.0
	}

	// Count buy vs sell trades
	var buyCount, sellCount int
	for e := pd.tradeHistory.Front(); e != nil; e = e.Next() {
		trade := e.Value.(TradePoint)
		if trade.Side == "buy" {
			buyCount++
		} else {
			sellCount++
		}
	}

	totalTrades := buyCount + sellCount
	if totalTrades == 0 {
		return 0.0
	}

	buyRatio := float64(buyCount) / float64(totalTrades)

	if buyRatio < 0.6 {
		return 0.0
	} else if buyRatio >= 0.9 {
		return 1.0
	} else {
		// Linear interpolation between 0.6 and 0.9
		return (buyRatio - 0.6) / 0.3
	}
}

// calculateVolumeConsistencyScore calculates score for volume consistency
func (pd *PumpDetector) calculateVolumeConsistencyScore() float64 {
	if pd.volumeHistory.Len() < 2 {
		return 0.0
	}

	// Calculate coefficient of variation for volume
	var volumes []float64
	var sum float64

	for e := pd.volumeHistory.Front(); e != nil; e = e.Next() {
		point := e.Value.(VolumePoint)
		volumes = append(volumes, point.Volume)
		sum += point.Volume
	}

	mean := sum / float64(len(volumes))

	// Calculate variance
	var variance float64
	for _, v := range volumes {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(len(volumes))

	// Calculate standard deviation and coefficient of variation
	stdDev := math.Sqrt(variance)
	if mean > 0 {
		coeffVar := stdDev / mean

		// Lower coefficient of variation = more consistent volume = higher score
		// In pump scenarios, volume is often inconsistent (spiky)
		// So we invert the score: more consistent = lower score
		if coeffVar < 0.1 {
			return 0.2 // Very consistent volume (not pumping)
		} else if coeffVar > 1.0 {
			return 0.9 // Very inconsistent volume (likely pumping)
		} else {
			// Linear interpolation
			return 0.2 + (coeffVar-0.1)*0.7/0.9
		}
	}

	return 0.0
}

// calculateConfidence calculates confidence level based on data quality
func (pd *PumpDetector) calculateConfidence() float64 {
	confidence := 0.0

	// 1. Data points confidence (0-0.4)
	dataPoints := pd.priceHistory.Len()
	if dataPoints >= 30 {
		confidence += 0.4
	} else if dataPoints >= 10 {
		confidence += 0.2
	} else if dataPoints >= 5 {
		confidence += 0.1
	}

	// 2. Volume confidence (0-0.3)
	if pd.stats.TotalVolume > pd.volumeThreshold {
		confidence += 0.3
	} else if pd.stats.TotalVolume > pd.volumeThreshold/2 {
		confidence += 0.15
	}

	// 3. Time window confidence (0-0.3)
	windowCoverage := float64(pd.stats.DataPoints) / float64(pd.windowSize/time.Second)
	if windowCoverage >= 0.8 {
		confidence += 0.3
	} else if windowCoverage >= 0.5 {
		confidence += 0.15
	} else if windowCoverage >= 0.2 {
		confidence += 0.05
	}

	return math.Min(confidence, 1.0)
}

// Start starts the pump detector in background
func (pd *PumpDetector) Start() {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	if pd.isRunning {
		return
	}

	pd.isRunning = true
	go pd.run()
}

// Stop stops the pump detector
func (pd *PumpDetector) Stop() {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	if !pd.isRunning {
		return
	}

	pd.isRunning = false
	close(pd.stopChan)
}

// run runs the pump detector in background
func (pd *PumpDetector) run() {
	ticker := time.NewTicker(pd.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-pd.stopChan:
			return
		case <-ticker.C:
			pd.CalculateMetrics()
		}
	}
}

// GetStats returns current pump detection statistics
func (pd *PumpDetector) GetStats() PumpStats {
	pd.mu.RLock()
	defer pd.mu.RUnlock()
	return pd.stats
}

// Reset resets the pump detector
func (pd *PumpDetector) Reset() {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	pd.priceHistory.Init()
	pd.volumeHistory.Init()
	pd.tradeHistory.Init()

	pd.stats = PumpStats{
		WindowSize: pd.windowSize,
	}
}