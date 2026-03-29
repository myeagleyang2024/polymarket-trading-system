package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"polymarket-trading/internal/backtest"
)

func main() {
	// 命令行参数
	var (
		configPath    = flag.String("config", "configs/backtest.json", "回测配置文件路径")
		marketDataPath = flag.String("market-data", "data/market_data.csv", "市场数据文件路径")
		signalsPath   = flag.String("signals", "data/trading_signals.csv", "交易信号文件路径")
		outputDir     = flag.String("output", "results", "输出目录")
		format        = flag.String("format", "json", "输出格式 (json, csv, both)")
		generateSample = flag.Bool("generate-sample", false, "生成示例数据")
		verbose       = flag.Bool("verbose", false, "详细输出")
	)
	
	flag.Parse()
	
	// 创建输出目录
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}
	
	// 数据加载器
	loader := backtest.NewDataLoader()
	
	// 生成示例数据
	if *generateSample {
		generateSampleData(loader)
		return
	}
	
	// 加载配置
	config, err := loadConfig(loader, *configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	
	// 加载市场数据
	marketData, err := loadMarketData(loader, *marketDataPath)
	if err != nil {
		log.Fatalf("Failed to load market data: %v", err)
	}
	
	// 加载交易信号
	tradingSignals, err := loadTradingSignals(loader, *signalsPath)
	if err != nil {
		log.Fatalf("Failed to load trading signals: %v", err)
	}
	
	if *verbose {
		log.Printf("Loaded %d market data points", len(marketData))
		log.Printf("Loaded %d trading signals", len(tradingSignals))
		log.Printf("Backtest period: %s to %s", 
			config.StartTime.Format("2006-01-02"), 
			config.EndTime.Format("2006-01-02"))
		log.Printf("Initial capital: $%.2f", config.InitialCapital)
	}
	
	// 创建回测引擎
	engine := backtest.NewEngine(config)
	
	// 添加数据
	if err := engine.AddMarketData(marketData); err != nil {
		log.Fatalf("Failed to add market data: %v", err)
	}
	
	if err := engine.AddTradingSignals(tradingSignals); err != nil {
		log.Fatalf("Failed to add trading signals: %v", err)
	}
	
	// 运行回测
	log.Println("Running backtest...")
	startTime := time.Now()
	
	result, err := engine.Run()
	if err != nil {
		log.Fatalf("Backtest failed: %v", err)
	}
	
	duration := time.Since(startTime)
	log.Printf("Backtest completed in %v", duration)
	
	// 生成报告
	report := engine.GenerateReport()
	
	// 输出结果
	if err := outputResults(result, report, *outputDir, *format); err != nil {
		log.Fatalf("Failed to output results: %v", err)
	}
	
	// 显示摘要
	displaySummary(result, report)
	
	log.Printf("Results saved to: %s", *outputDir)
}

// loadConfig 加载配置
func loadConfig(loader *backtest.DataLoader, path string) (backtest.BacktestConfig, error) {
	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// 使用默认配置
		return createDefaultConfig(), nil
	}
	
	return loader.LoadConfigFromJSON(path)
}

// createDefaultConfig 创建默认配置
func createDefaultConfig() backtest.BacktestConfig {
	now := time.Now()
	
	return backtest.BacktestConfig{
		StartTime: now.AddDate(0, 0, -30), // 30天前
		EndTime:   now,
		InitialCapital: 10000,
		TransactionFee: 0.001, // 0.1%
		Slippage:       0.0005, // 0.05%
		PositionSizing: struct {
			FixedAmount   float64 `json:"fixed_amount"`
			Percentage    float64 `json:"percentage"`
			MaxPosition   float64 `json:"max_position"`
			MinPosition   float64 `json:"min_position"`
		}{
			FixedAmount: 0,
			Percentage:  10, // 10% of capital
			MaxPosition: 5000,
			MinPosition: 100,
		},
		RiskManagement: struct {
			StopLoss      float64 `json:"stop_loss"`
			TakeProfit    float64 `json:"take_profit"`
			TrailingStop  float64 `json:"trailing_stop"`
			MaxDrawdown   float64 `json:"max_drawdown"`
			MaxConsecutiveLosses int `json:"max_consecutive_losses"`
		}{
			StopLoss:      5, // 5%
			TakeProfit:    10, // 10%
			TrailingStop:  3, // 3%
			MaxDrawdown:   20, // 20%
			MaxConsecutiveLosses: 5,
		},
		Strategy: struct {
			MinConfidence   float64 `json:"min_confidence"`
			MinRiskReward   float64 `json:"min_risk_reward"`
			MaxHoldingHours int     `json:"max_holding_hours"`
		}{
			MinConfidence:   0.7,
			MinRiskReward:   1.5,
			MaxHoldingHours: 48,
		},
	}
}

// loadMarketData 加载市场数据
func loadMarketData(loader *backtest.DataLoader, path string) ([]backtest.MarketData, error) {
	ext := filepath.Ext(path)
	
	switch ext {
	case ".csv":
		return loader.LoadMarketDataFromCSV(path)
	case ".json":
		return loader.LoadMarketDataFromJSON(path)
	default:
		return nil, fmt.Errorf("unsupported file format: %s", ext)
	}
}

// loadTradingSignals 加载交易信号
func loadTradingSignals(loader *backtest.DataLoader, path string) ([]backtest.TradingSignal, error) {
	ext := filepath.Ext(path)
	
	switch ext {
	case ".csv":
		return loader.LoadTradingSignalsFromCSV(path)
	case ".json":
		return loader.LoadTradingSignalsFromJSON(path)
	default:
		return nil, fmt.Errorf("unsupported file format: %s", ext)
	}
}

// outputResults 输出结果
func outputResults(result *backtest.BacktestResult, report *backtest.PerformanceReport, outputDir, format string) error {
	timestamp := time.Now().Format("20060102_150405")
	
	switch format {
	case "json", "both":
		// 输出完整结果
		resultPath := filepath.Join(outputDir, fmt.Sprintf("backtest_result_%s.json", timestamp))
		if err := saveJSON(result, resultPath); err != nil {
			return err
		}
		
		// 输出报告
		reportPath := filepath.Join(outputDir, fmt.Sprintf("performance_report_%s.json", timestamp))
		if err := saveJSON(report, reportPath); err != nil {
			return err
		}
		
		fallthrough
		
	case "csv":
		// 输出交易记录
		tradesPath := filepath.Join(outputDir, fmt.Sprintf("trades_%s.csv", timestamp))
		if err := exportTradesToCSV(result, tradesPath); err != nil {
			return err
		}
		
		// 输出权益曲线
		equityPath := filepath.Join(outputDir, fmt.Sprintf("equity_curve_%s.csv", timestamp))
		if err := exportEquityCurveToCSV(result, equityPath); err != nil {
			return err
		}
		
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
	
	return nil
}

// saveJSON 保存JSON
func saveJSON(data interface{}, path string) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %v", err)
	}
	
	return os.WriteFile(path, jsonData, 0644)
}

// exportTradesToCSV 导出交易记录到CSV
func exportTradesToCSV(result *backtest.BacktestResult, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	
	writer := csv.NewWriter(file)
	defer writer.Flush()
	
	// 写入标题
	headers := []string{
		"TradeID", "MarketID", "Signal", "EntryTime", "EntryPrice",
		"ExitTime", "ExitPrice", "PositionSize", "PnL", "PnLPercent",
		"Fee", "Slippage", "Status", "ExitReason",
	}
	
	if err := writer.Write(headers); err != nil {
		return err
	}
	
	// 写入数据
	for _, trade := range result.Trades {
		record := []string{
			trade.TradeID,
			trade.MarketID,
			trade.Signal,
			trade.EntryTime.Format(time.RFC3339),
			fmt.Sprintf("%.6f", trade.EntryPrice),
			trade.ExitTime.Format(time.RFC3339),
			fmt.Sprintf("%.6f", trade.ExitPrice),
			fmt.Sprintf("%.6f", trade.PositionSize),
			fmt.Sprintf("%.6f", trade.PnL),
			fmt.Sprintf("%.2f", trade.PnLPercent),
			fmt.Sprintf("%.6f", trade.Fee),
			fmt.Sprintf("%.6f", trade.Slippage),
			trade.Status,
			trade.ExitReason,
		}
		
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	
	return nil
}

// exportEquityCurveToCSV 导出权益曲线到CSV
func exportEquityCurveToCSV(result *backtest.BacktestResult, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	
	writer := csv.NewWriter(file)
	defer writer.Flush()
	
	// 写入标题
	headers := []string{"Timestamp", "Equity", "Drawdown"}
	if err := writer.Write(headers); err != nil {
		return err
	}
	
	// 写入数据
	for i, equity := range result.EquityCurve {
		record := []string{
			equity.Timestamp.Format(time.RFC3339),
			fmt.Sprintf("%.2f", equity.Value),
		}
		
		// 添加回撤数据
		if i < len(result.DrawdownCurve) {
			record = append(record, fmt.Sprintf("%.2f", result.DrawdownCurve[i].Drawdown))
		} else {
			record = append(record, "0.00")
		}
		
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	
	return nil
}

// displaySummary 显示摘要
func displaySummary(result *backtest.BacktestResult, report *backtest.PerformanceReport) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("BACKTEST SUMMARY")
	fmt.Println(strings.Repeat("=", 80))
	
	fmt.Printf("\n📊 Performance Metrics:\n")
	fmt.Printf("   Initial Capital: $%.2f\n", report.Summary.InitialCapital)
	fmt.Printf("   Final Capital:   $%.2f\n", report.Summary.FinalCapital)
	fmt.Printf("   Total Return:    %.2f%%\n", report.Summary.TotalReturn)
	fmt.Printf("   Annual Return:   %.2f%%\n", report.Summary.AnnualReturn)
	fmt.Printf("   Total PnL:       $%.2f\n", result.TotalPnL)
	
	fmt.Printf("\n📈 Risk Metrics:\n")
	fmt.Printf("   Max Drawdown:    %.2f%%\n", report.RiskMetrics.MaxDrawdown)
	fmt.Printf("   Sharpe Ratio:    %.2f\n", report.RiskMetrics.SharpeRatio)
	fmt.Printf("   Sortino Ratio:   %.2f\n", report.RiskMetrics.SortinoRatio)
	fmt.Printf("   Volatility:      %.2f%%\n", report.RiskMetrics.Volatility)
	
	fmt.Printf("\n🎯 Trade Statistics:\n")
	fmt.Printf("   Total Trades:    %d\n", report.Summary.TotalTrades)
	fmt.Printf("   Win Rate:        %.1f%%\n", report.Summary.WinRate)
	fmt.Printf("   Profit Factor:   %.2f\n", report.Summary.ProfitFactor)
	fmt.Printf("   Avg Win:         $%.2f\n", report.TradeAnalysis.AvgWinAmount)
	fmt.Printf("   Avg Loss:        $%.2f\n", report.TradeAnalysis.AvgLossAmount)
	fmt.Printf("   Largest Win:     $%.2f\n", report.TradeAnalysis.LargestWin)
	fmt.Printf("   Largest Loss:    $%.2f\n", report.TradeAnalysis.LargestLoss)
	
	fmt.Printf("\n⏱️  Time Statistics:\n")
	fmt.Printf("   Duration:        %.1f days\n", result.DurationDays)
	fmt.Printf("   Avg Holding:     %.1f hours\n", report.TradeAnalysis.AvgHoldingTime)
	fmt.Printf("   Total Fees:      $%.2f\n", result.TotalFees)
	fmt.Printf("   Total Slippage:  $%.2f\n", result.TotalSlippage)
	
	// 显示市场表现
	if len(result.MarketStats) > 0 {
		fmt.Printf("\n🏆 Top Performing Markets:\n")
		for i, market := range report.MarketAnalysis.TopMarkets {
			if i >= 3 { // 只显示前3名
				break
			}
			fmt.Printf("   %d. %s: $%.2f (%.1f%% win rate, %d trades)\n",
				i+1, market.MarketID, market.TotalPnL, market.WinRate, market.Trades)
		}
	}
	
	fmt.Println(strings.Repeat("=", 80))
}

// generateSampleData 生成示例数据
func generateSampleData(loader *backtest.DataLoader) {
	log.Println("Generating sample data...")
	
	// 创建数据目录
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}
	
	// 生成示例市场数据
	marketData := loader.GenerateSampleMarketData("market_001", 90, 100.0)
	
	// 保存市场数据
	marketDataPath := "data/sample_market_data.csv"
	if err := saveMarketDataToCSV(marketData, marketDataPath); err != nil {
		log.Fatalf("Failed to save market data: %v", err)
	}
	
	// 生成示例交易信号
	tradingSignals := loader.GenerateSampleTradingSignals("market_001", 30)
	
	// 保存交易信号
	signalsPath := "data/sample_trading_signals.csv"
	if err := saveTradingSignalsToCSV(tradingSignals, signalsPath); err != nil {
		log.Fatalf("Failed to save trading signals: %v", err)
	}
	
	// 生成示例配置
	config := createDefaultConfig()
	configPath := "configs/sample_backtest.json"
	if err := loader.SaveConfigToJSON(config, configPath); err != nil {
		log.Fatalf("Failed to save config: %v", err)
	}
	
	log.Printf("Sample data generated:")
	log.Printf("  Market data: %s (%d records)", marketDataPath, len(marketData))
	log.Printf("  Trading signals: %s (%d signals)", signalsPath, len(tradingSignals))
	log.Printf("  Config: %s", configPath)
	log.Println("\nRun backtest with: go run cmd/backtest/main.go --market-data data/sample_market_data.csv --signals data/sample_trading_signals.csv")
}

// saveMarketDataToCSV 保存市场数据到CSV
func saveMarketDataToCSV(data []backtest.MarketData, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	
	writer := csv.NewWriter(file)
	defer writer.Flush()
	
	// 写入标题
	headers := []string{
		"timestamp", "market_id", "market_title", "price", "volume",
		"high", "low", "open", "close",
	}
	
	if err := writer.Write(headers); err != nil {
		return err
	}
	
	// 写入数据
	for _, d := range data {
		record := []string{
			d.Timestamp.Format(time.RFC3339),
			d.MarketID,
			d.MarketTitle,
			fmt.Sprintf("%.6f", d.Price),
			fmt.Sprintf("%.2f", d.Volume),
			fmt.Sprintf("%.6f", d.High),
			fmt.Sprintf("%.6f", d.Low),
			fmt.Sprintf("%.6f", d.Open),
			fmt.Sprintf("%.6f", d.Close),
		}
		
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	
	return nil
}

// saveTradingSignalsToCSV 保存交易信号到CSV
func saveTradingSignalsToCSV(signals []backtest.TradingSignal, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	
	writer := csv.NewWriter(file)
	defer writer.Flush()
	
	// 写入标题
	headers := []string{
		"timestamp", "market_id", "signal", "confidence", "entry_price",
		"target_price", "stop_loss", "position_size", "risk_reward",
		"rationale", "source",
	}
	
	if err := writer.Write(headers); err != nil {
		return err
	}
	
	// 写入数据
	for _, s := range signals {
		record := []string{
			s.Timestamp.Format(time.RFC3339),
			s.MarketID,
			s.Signal,
			fmt.Sprintf("%.4f", s.Confidence),
			fmt.Sprintf("%.6f", s.EntryPrice),
			fmt.Sprintf("%.6f", s.TargetPrice),
			fmt.Sprintf("%.6f", s.StopLoss),
			fmt.Sprintf("%.6f", s.PositionSize),
			fmt.Sprintf("%.2f", s.RiskReward),
			s.Rationale,
			s.Source,
		}
		
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	
	return nil
}