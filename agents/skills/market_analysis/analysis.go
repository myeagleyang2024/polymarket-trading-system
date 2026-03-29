package analyzer

import (
	"encoding/json"
	"fmt"
	"time"
)

// MarketData represents market data from Polymarket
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

// OrderBook represents the order book
type OrderBook struct {
	Bids [][]float64 `json:"bids"`
	Asks [][]float64 `json:"asks"`
}

// AnalysisResult represents the analysis result
type AnalysisResult struct {
	MarketID      string    `json:"market_id"`
	Timestamp     time.Time `json:"timestamp"`
	Signals       []Signal  `json:"signals"`
	Confidence    float64   `json:"confidence"`
	Recommendation string   `json:"recommendation"`
}

// Signal represents a trading signal
type Signal struct {
	Type        string    `json:"type"`        // "buy", "sell", "hold"
	Strength    float64   `json:"strength"`    // 0.0 to 1.0
	Confidence  float64   `json:"confidence"`  // 0.0 to 1.0
	Reason      string    `json:"reason"`
	Indicators  map[string]float64 `json:"indicators"`
	Price       float64   `json:"price"`
	Threshold   float64   `json:"threshold"`
}

// Indicator calculations
type IndicatorCalculator struct{}

// CalculateRSI calculates the Relative Strength Index
func (ic *IndicatorCalculator) CalculateRSI(prices []float64, period int) float64 {
	if len(prices) < period+1 {
		return 50.0
	}

	// Calculate price changes
	var gains, losses float64
	for i := 1; i <= period; i++ {
		change := prices[i] - prices[i-1]
		if change > 0 {
			gains += change
		} else {
			losses += -change
		}
	}

	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)

	if avgLoss == 0 {
		return 100.0
	}

	rs := avgGain / avgLoss
	return 100.0 - (100.0 / (1.0 + rs))
}

// CalculateMACD calculates the Moving Average Convergence Divergence
func (ic *IndicatorCalculator) CalculateMACD(prices []float64, fastPeriod, slowPeriod, signalPeriod int) (macd, signal, histogram float64) {
	if len(prices) < slowPeriod+signalPeriod+1 {
		return 0, 0, 0
	}

	// Calculate EMAs
	emaFast := ic.calculateEMA(prices, fastPeriod)
	emaSlow := ic.calculateEMA(prices, slowPeriod)

	// Calculate MACD line
	macd = emaFast - emaSlow

	// Calculate signal line (EMA of MACD)
	var macdValues []float64
	for _, price := range prices {
		emaFast = ic.calculateEMA(prices, fastPeriod)
		emaSlow = ic.calculateEMA(prices, slowPeriod)
		macdValues = append(macdValues, emaFast-emaSlow)
	}
	signal = ic.calculateEMA(macdValues, signalPeriod)

	// Calculate histogram
	histogram = macd - signal

	return
}

// calculateEMA calculates the Exponential Moving Average
func (ic *IndicatorCalculator) calculateEMA(prices []float64, period int) float64 {
	if len(prices) < period {
		return 0
	}

	k := 2.0 / float64(period+1)
	ema := prices[0]

	for i := 1; i < len(prices); i++ {
		ema = (prices[i] - ema) * k + ema
	}

	return ema
}

// CalculateBollingerBands calculates Bollinger Bands
func (ic *IndicatorCalculator) CalculateBollingerBands(prices []float64, period int, stdDev float64) (upper, middle, lower float64) {
	if len(prices) < period {
		return 0, 0, 0
	}

	// Calculate middle band (SMA)
	sum := 0.0
	for _, price := range prices[:period] {
		sum += price
	}
	middle = sum / float64(period)

	// Calculate standard deviation
	variance := 0.0
	for _, price := range prices[:period] {
		diff := price - middle
		variance += diff * diff
	}
	std := (variance / float64(period)) * stdDev

	upper = middle + std
	lower = middle - std

	return
}

// AnalyzeMarket performs market analysis
func (ic *IndicatorCalculator) AnalyzeMarket(data MarketData, config AnalysisConfig) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MarketID:     data.MarketID,
		Timestamp:    data.Timestamp,
		Signals:      []Signal{},
		Confidence:   0.0,
		Recommendation: "hold",
	}

	// Calculate indicators
	rsi := ic.CalculateRSI(data.PriceHistory, config.RSIPeriod)
	macd, signal, hist := ic.CalculateMACD(data.PriceHistory, config.MACDFastPeriod, config.MACDSlowPeriod, config.MACDSignalPeriod)
	upper, middle, lower := ic.CalculateBollingerBands(data.PriceHistory, config.BollingerPeriod, config.BollingerStdDev)

	// Analyze signals
	if rsi > config.RSIOverbought {
		result.Signals = append(result.Signals, Signal{
			Type:        "sell",
			Strength:    (rsi - config.RSIOverbought) / (100 - config.RSIOverbought),
			Confidence:  rsi / 100.0,
			Reason:      fmt.Sprintf("RSI is overbought at %.2f", rsi),
			Indicators: map[string]float64{
				"RSI": rsi,
			},
			Price:     data.ClosePrice,
			Threshold: config.RSIOverbought,
		})
	}

	if rsi < config.RSIOversold {
		result.Signals = append(result.Signals, Signal{
			Type:        "buy",
			Strength:    (config.RSIOversold - rsi) / config.RSIOversold,
			Confidence:  rsi / 100.0,
			Reason:      fmt.Sprintf("RSI is oversold at %.2f", rsi),
			Indicators: map[string]float64{
				"RSI": rsi,
			},
			Price:     data.ClosePrice,
			Threshold: config.RSIOversold,
		})
	}

	if macd > signal && hist > 0 {
		result.Signals = append(result.Signals, Signal{
			Type:        "buy",
			Strength:    hist / 10.0,
			Confidence:  0.7,
			Reason:      "MACD crossover bullish",
			Indicators: map[string]float64{
				"MACD":  macd,
				"Signal": signal,
				"Histogram": hist,
			},
			Price:     data.ClosePrice,
			Threshold: 0,
		})
	}

	if macd < signal && hist < 0 {
		result.Signals = append(result.Signals, Signal{
			Type:        "sell",
			Strength:    -hist / 10.0,
			Confidence:  0.7,
			Reason:      "MACD crossover bearish",
			Indicators: map[string]float64{
				"MACD":  macd,
				"Signal": signal,
				"Histogram": hist,
			},
			Price:     data.ClosePrice,
			Threshold: 0,
		})
	}

	// Determine recommendation
	if len(result.Signals) > 0 {
		var buyStrength, sellStrength float64
		for _, sig := range result.Signals {
			if sig.Type == "buy" {
				buyStrength += sig.Strength
			} else {
				sellStrength += sig.Strength
			}
		}

		if buyStrength > sellStrength {
			result.Recommendation = "buy"
		} else if sellStrength > buyStrength {
			result.Recommendation = "sell"
		} else {
			result.Recommendation = "hold"
		}

		// Calculate overall confidence
		result.Confidence = (buyStrength + sellStrength) / float64(len(result.Signals))
	}

	return result, nil
}

// AnalysisConfig contains analysis parameters
type AnalysisConfig struct {
	PriceHistory []float64 `json:"price_history"`
	RSIPeriod    int       `json:"rsi_period"`
	RSIOverbought float64  `json:"rsi_overbought"`
	RSIOversold  float64  `json:"rsi_oversold"`
	MACDFastPeriod int     `json:"macd_fast_period"`
	MACDSlowPeriod int     `json:"macd_slow_period"`
	MACDSignalPeriod int   `json:"macd_signal_period"`
	BollingerPeriod int    `json:"bollinger_period"`
	BollingerStdDev float64 `json:"bollinger_std_dev"`
}

// ToJSON converts analysis result to JSON
func (ar *AnalysisResult) ToJSON() (string, error) {
	data, err := json.Marshal(ar)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// FromJSON creates analysis result from JSON
func FromJSON(data string) (*AnalysisResult, error) {
	var result AnalysisResult
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		return nil, err
	}
	return &result, nil
}
