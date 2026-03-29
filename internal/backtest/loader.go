package backtest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"strconv"
	"time"
)

// DataLoader 数据加载器
type DataLoader struct{}

// NewDataLoader 创建数据加载器
func NewDataLoader() *DataLoader {
	return &DataLoader{}
}

// LoadMarketDataFromCSV 从CSV加载市场数据
func (dl *DataLoader) LoadMarketDataFromCSV(path string) ([]MarketData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %v", err)
	}
	defer file.Close()
	
	reader := csv.NewReader(file)
	
	// 读取标题行
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read headers: %v", err)
	}
	
	// 创建列索引映射
	colIndex := make(map[string]int)
	for i, header := range headers {
		colIndex[header] = i
	}
	
	var data []MarketData
	
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read record: %v", err)
		}
		
		marketData, err := dl.parseMarketDataRecord(record, colIndex)
		if err != nil {
			return nil, err
		}
		
		data = append(data, marketData)
	}
	
	return data, nil
}

// parseMarketDataRecord 解析市场数据记录
func (dl *DataLoader) parseMarketDataRecord(record []string, colIndex map[string]int) (MarketData, error) {
	var data MarketData
	var err error
	
	// 解析时间戳
	if idx, ok := colIndex["timestamp"]; ok && idx < len(record) {
		data.Timestamp, err = time.Parse(time.RFC3339, record[idx])
		if err != nil {
			// 尝试其他格式
			data.Timestamp, err = time.Parse("2006-01-02 15:04:05", record[idx])
			if err != nil {
				return data, fmt.Errorf("failed to parse timestamp: %v", err)
			}
		}
	}
	
	// 解析市场ID
	if idx, ok := colIndex["market_id"]; ok && idx < len(record) {
		data.MarketID = record[idx]
	}
	
	if idx, ok := colIndex["market_title"]; ok && idx < len(record) {
		data.MarketTitle = record[idx]
	}
	
	// 解析价格
	if idx, ok := colIndex["price"]; ok && idx < len(record) {
		data.Price, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return data, fmt.Errorf("failed to parse price: %v", err)
		}
	}
	
	// 解析成交量
	if idx, ok := colIndex["volume"]; ok && idx < len(record) {
		data.Volume, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return data, fmt.Errorf("failed to parse volume: %v", err)
		}
	}
	
	// 解析OHLC数据（可选）
	if idx, ok := colIndex["high"]; ok && idx < len(record) && record[idx] != "" {
		data.High, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return data, fmt.Errorf("failed to parse high: %v", err)
		}
	}
	
	if idx, ok := colIndex["low"]; ok && idx < len(record) && record[idx] != "" {
		data.Low, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return data, fmt.Errorf("failed to parse low: %v", err)
		}
	}
	
	if idx, ok := colIndex["open"]; ok && idx < len(record) && record[idx] != "" {
		data.Open, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return data, fmt.Errorf("failed to parse open: %v", err)
		}
	}
	
	if idx, ok := colIndex["close"]; ok && idx < len(record) && record[idx] != "" {
		data.Close, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return data, fmt.Errorf("failed to parse close: %v", err)
		}
	}
	
	return data, nil
}

// LoadTradingSignalsFromCSV 从CSV加载交易信号
func (dl *DataLoader) LoadTradingSignalsFromCSV(path string) ([]TradingSignal, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %v", err)
	}
	defer file.Close()
	
	reader := csv.NewReader(file)
	
	// 读取标题行
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read headers: %v", err)
	}
	
	// 创建列索引映射
	colIndex := make(map[string]int)
	for i, header := range headers {
		colIndex[header] = i
	}
	
	var signals []TradingSignal
	
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read record: %v", err)
		}
		
		signal, err := dl.parseTradingSignalRecord(record, colIndex)
		if err != nil {
			return nil, err
		}
		
		signals = append(signals, signal)
	}
	
	return signals, nil
}

// parseTradingSignalRecord 解析交易信号记录
func (dl *DataLoader) parseTradingSignalRecord(record []string, colIndex map[string]int) (TradingSignal, error) {
	var signal TradingSignal
	var err error
	
	// 解析时间戳
	if idx, ok := colIndex["timestamp"]; ok && idx < len(record) {
		signal.Timestamp, err = time.Parse(time.RFC3339, record[idx])
		if err != nil {
			signal.Timestamp, err = time.Parse("2006-01-02 15:04:05", record[idx])
			if err != nil {
				return signal, fmt.Errorf("failed to parse timestamp: %v", err)
			}
		}
	}
	
	// 解析市场ID
	if idx, ok := colIndex["market_id"]; ok && idx < len(record) {
		signal.MarketID = record[idx]
	}
	
	// 解析信号
	if idx, ok := colIndex["signal"]; ok && idx < len(record) {
		signal.Signal = record[idx]
	}
	
	// 解析置信度
	if idx, ok := colIndex["confidence"]; ok && idx < len(record) {
		signal.Confidence, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return signal, fmt.Errorf("failed to parse confidence: %v", err)
		}
	}
	
	// 解析入场价格
	if idx, ok := colIndex["entry_price"]; ok && idx < len(record) && record[idx] != "" {
		signal.EntryPrice, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return signal, fmt.Errorf("failed to parse entry_price: %v", err)
		}
	}
	
	// 解析目标价格
	if idx, ok := colIndex["target_price"]; ok && idx < len(record) && record[idx] != "" {
		signal.TargetPrice, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return signal, fmt.Errorf("failed to parse target_price: %v", err)
		}
	}
	
	// 解析止损价格
	if idx, ok := colIndex["stop_loss"]; ok && idx < len(record) && record[idx] != "" {
		signal.StopLoss, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return signal, fmt.Errorf("failed to parse stop_loss: %v", err)
		}
	}
	
	// 解析仓位大小
	if idx, ok := colIndex["position_size"]; ok && idx < len(record) && record[idx] != "" {
		signal.PositionSize, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return signal, fmt.Errorf("failed to parse position_size: %v", err)
		}
	}
	
	// 解析风险回报比
	if idx, ok := colIndex["risk_reward"]; ok && idx < len(record) && record[idx] != "" {
		signal.RiskReward, err = strconv.ParseFloat(record[idx], 64)
		if err != nil {
			return signal, fmt.Errorf("failed to parse risk_reward: %v", err)
		}
	}
	
	// 解析理由
	if idx, ok := colIndex["rationale"]; ok && idx < len(record) {
		signal.Rationale = record[idx]
	}
	
	// 解析来源
	if idx, ok := colIndex["source"]; ok && idx < len(record) {
		signal.Source = record[idx]
	}
	
	return signal, nil
}

// LoadMarketDataFromJSON 从JSON加载市场数据
func (dl *DataLoader) LoadMarketDataFromJSON(path string) ([]MarketData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read JSON file: %v", err)
	}
	
	var marketData []MarketData
	if err := json.Unmarshal(data, &marketData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %v", err)
	}
	
	return marketData, nil
}

// LoadTradingSignalsFromJSON 从JSON加载交易信号
func (dl *DataLoader) LoadTradingSignalsFromJSON(path string) ([]TradingSignal, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read JSON file: %v", err)
	}
	
	var signals []TradingSignal
	if err := json.Unmarshal(data, &signals); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %v", err)
	}
	
	return signals, nil
}

// LoadConfigFromJSON 从JSON加载配置
func (dl *DataLoader) LoadConfigFromJSON(path string) (BacktestConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return BacktestConfig{}, fmt.Errorf("failed to read JSON file: %v", err)
	}
	
	var config BacktestConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("failed to unmarshal JSON: %v", err)
	}
	
	return config, nil
}

// SaveConfigToJSON 保存配置到JSON
func (dl *DataLoader) SaveConfigToJSON(config BacktestConfig, path string) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}
	
	return os.WriteFile(path, data, 0644)
}

// GenerateSampleMarketData 生成示例市场数据
func (dl *DataLoader) GenerateSampleMarketData(marketID string, days int, startPrice float64) []MarketData {
	var data []MarketData
	startTime := time.Now().AddDate(0, 0, -days)
	
	price := startPrice
	volume := 1000.0
	
	for i := 0; i < days*24; i++ { // 每小时一个数据点
		timestamp := startTime.Add(time.Duration(i) * time.Hour)
		
		// 模拟价格波动
		change := (randFloat() - 0.5) * 0.02 // ±1%波动
		price = price * (1 + change)
		
		// 模拟成交量变化
		volumeChange := (randFloat() - 0.5) * 0.1
		volume = math.Max(100, volume*(1+volumeChange))
		
		marketData := MarketData{
			Timestamp:   timestamp,
			MarketID:    marketID,
			MarketTitle: fmt.Sprintf("Sample Market %s", marketID),
			Price:       price,
			Volume:      volume,
			High:        price * (1 + randFloat()*0.01),
			Low:         price * (1 - randFloat()*0.01),
			Open:        price,
			Close:       price,
		}
		
		data = append(data, marketData)
	}
	
	return data
}

// GenerateSampleTradingSignals 生成示例交易信号
func (dl *DataLoader) GenerateSampleTradingSignals(marketID string, days int) []TradingSignal {
	var signals []TradingSignal
	startTime := time.Now().AddDate(0, 0, -days)
	
	for i := 0; i < days; i++ {
		timestamp := startTime.Add(time.Duration(i*24) * time.Hour)
		
		// 随机生成信号
		signalType := "BUY"
		if randFloat() > 0.6 {
			signalType = "SELL"
		}
		
		confidence := 0.7 + randFloat()*0.3 // 0.7-1.0
		entryPrice := 100.0 + (randFloat()-0.5)*20
		
		signal := TradingSignal{
			Timestamp:    timestamp,
			MarketID:     marketID,
			Signal:       signalType,
			Confidence:   confidence,
			EntryPrice:   entryPrice,
			TargetPrice:  entryPrice * (1 + 0.05), // 5%目标
			StopLoss:     entryPrice * (1 - 0.03), // 3%止损
			PositionSize: 1000.0 / entryPrice,
			RiskReward:   1.67, // 5%/3%
			Rationale:    "Sample trading signal",
			Source:       "sample",
		}
		
		signals = append(signals, signal)
	}
	
	return signals
}

// 辅助函数
func randFloat() float64 {
	return float64(rng.Intn(10000)) / 10000.0
}

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func init() {
	// 初始化随机数生成器
}