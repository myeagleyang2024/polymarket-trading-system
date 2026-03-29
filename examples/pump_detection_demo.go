package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"polymarket-trading/internal/market"
)

func main() {
	fmt.Println("=== 爆拉检测模型 (Pump Detection Model) ===")
	fmt.Println()

	// 1. 创建配置
	config := market.PumpConfig{
		WindowSize:      60 * time.Second, // 60秒滑动窗口
		UpdateInterval:  1 * time.Second,  // 每秒更新
		VolumeThreshold: 100.0,            // 最小成交量阈值
		PriceThreshold:  0.01,             // 1% 最小价格变化
		VolumeSpikeMin:  2.0,              // 2倍成交量异常
		BuyPressureMin:  0.7,              // 70% 买入压力
		ScoreThreshold:  0.8,              // 80% 爆拉得分阈值
		ConfidenceMin:   0.6,              // 60% 置信度阈值
	}

	// 2. 创建爆拉检测器
	detector := market.NewPumpDetector(config)
	detector.Start()
	defer detector.Stop()

	fmt.Println("配置信息:")
	fmt.Printf("  滑动窗口: %v\n", config.WindowSize)
	fmt.Printf("  更新间隔: %v\n", config.UpdateInterval)
	fmt.Printf("  成交量阈值: %.0f\n", config.VolumeThreshold)
	fmt.Printf("  价格变化阈值: %.1f%%\n", config.PriceThreshold*100)
	fmt.Printf("  成交量异常阈值: %.1fx\n", config.VolumeSpikeMin)
	fmt.Printf("  买入压力阈值: %.1f%%\n", config.BuyPressureMin*100)
	fmt.Printf("  爆拉得分阈值: %.1f\n", config.ScoreThreshold)
	fmt.Printf("  置信度阈值: %.1f\n", config.ConfidenceMin)
	fmt.Println()

	// 3. 模拟数据 - 正常交易场景
	fmt.Println("阶段 1: 正常交易 (30秒)")
	simulateNormalTrading(detector, 30)

	// 等待计算
	time.Sleep(2 * time.Second)
	printStats(detector.GetStats(), "正常交易")

	// 4. 模拟数据 - 爆拉场景
	fmt.Println("\n阶段 2: 爆拉场景 (15秒)")
	simulatePumpScenario(detector, 15)

	// 等待计算
	time.Sleep(2 * time.Second)
	printStats(detector.GetStats(), "爆拉场景")

	// 5. 生成详细报告
	report := detector.GenerateReport("market_001")
	printReport(report)

	// 6. 指标解释
	fmt.Println("\n=== 指标解释 ===")
	explanation := market.PumpMetricsExplanation()
	for metric, desc := range explanation {
		fmt.Printf("  %s:\n", metric)
		fmt.Printf("    %s\n", desc)
	}

	// 7. 实时监控示例
	fmt.Println("\n=== 实时监控示例 ===")
	demoRealTimeMonitoring()
}

// simulateNormalTrading 模拟正常交易
func simulateNormalTrading(detector *market.PumpDetector, seconds int) {
	now := time.Now()
	basePrice := 100.0
	baseVolume := 50.0

	for i := 0; i < seconds; i++ {
		// 正常价格波动 (±2%)
		price := basePrice + (math.Sin(float64(i)/10.0) * 2.0)
		
		// 正常成交量波动
		volume := baseVolume + (math.Sin(float64(i)/5.0) * 10.0)
		
		// 平衡的买卖压力 (50/50)
		buyVolume := volume * 0.5
		sellVolume := volume * 0.5

		timestamp := now.Add(time.Duration(i) * time.Second)
		
		// 添加数据点
		detector.AddPrice(price, timestamp)
		detector.AddVolume(volume, buyVolume, sellVolume, timestamp)
		
		// 添加交易 (80% 买入, 20% 卖出 - 轻微买方优势)
		detector.AddTrade(price, volume*0.8, "buy", timestamp)
		detector.AddTrade(price, volume*0.2, "sell", timestamp)
		
		time.Sleep(50 * time.Millisecond) // 模拟实时数据流
	}
}

// simulatePumpScenario 模拟爆拉场景
func simulatePumpScenario(detector *market.PumpDetector, seconds int) {
	now := time.Now()
	basePrice := 100.0
	baseVolume := 50.0

	for i := 0; i < seconds; i++ {
		// 快速价格上涨 (每2秒涨5%)
		price := basePrice + float64(i)*5.0
		
		// 成交量激增 (5倍正常成交量)
		volume := baseVolume * 5.0
		
		// 极高的买入压力 (90% 买入)
		buyVolume := volume * 0.9
		sellVolume := volume * 0.1

		timestamp := now.Add(time.Duration(i) * time.Second)
		
		// 添加数据点
		detector.AddPrice(price, timestamp)
		detector.AddVolume(volume, buyVolume, sellVolume, timestamp)
		
		// 添加交易 (90% 买入, 10% 卖出)
		detector.AddTrade(price, volume*0.9, "buy", timestamp)
		detector.AddTrade(price, volume*0.1, "sell", timestamp)
		
		time.Sleep(50 * time.Millisecond) // 模拟实时数据流
	}
}

// printStats 打印统计信息
func printStats(stats market.PumpStats, scenario string) {
	fmt.Printf("\n%s统计:\n", scenario)
	fmt.Printf("  爆拉得分: %.3f", stats.PumpScore)
	if stats.PumpScore >= 0.8 {
		fmt.Printf(" ⚠️  (高风险)")
	} else if stats.PumpScore >= 0.6 {
		fmt.Printf(" ⚠️  (中风险)")
	} else {
		fmt.Printf(" ✅ (低风险)")
	}
	fmt.Println()
	
	fmt.Printf("  是否爆拉: %v", stats.IsPumping)
	if stats.IsPumping {
		fmt.Printf(" 🚨")
	}
	fmt.Println()
	
	fmt.Printf("  置信度: %.3f", stats.Confidence)
	if stats.Confidence >= 0.8 {
		fmt.Printf(" ✅ (高)")
	} else if stats.Confidence >= 0.6 {
		fmt.Printf(" ⚠️  (中)")
	} else {
		fmt.Printf(" ❌ (低)")
	}
	fmt.Println()
	
	fmt.Printf("  成交量异常: %.2fx", stats.VolumeSpike)
	if stats.VolumeSpike >= 5.0 {
		fmt.Printf(" 🚨 (极高)")
	} else if stats.VolumeSpike >= 2.0 {
		fmt.Printf(" ⚠️  (高)")
	} else {
		fmt.Printf(" ✅ (正常)")
	}
	fmt.Println()
	
	fmt.Printf("  买入压力: %.1f%%", stats.BuyPressure*100)
	if stats.BuyPressure >= 0.9 {
		fmt.Printf(" 🚨 (极高)")
	} else if stats.BuyPressure >= 0.7 {
		fmt.Printf(" ⚠️  (高)")
	} else {
		fmt.Printf(" ✅ (正常)")
	}
	fmt.Println()
	
	fmt.Printf("  价格变化: %.2f%%", stats.PriceChange*100)
	if stats.PriceChange >= 0.10 {
		fmt.Printf(" 🚨 (暴涨)")
	} else if stats.PriceChange >= 0.05 {
		fmt.Printf(" ⚠️  (快速上涨)")
	} else if stats.PriceChange >= 0.01 {
		fmt.Printf(" ✅ (温和上涨)")
	} else if stats.PriceChange <= -0.05 {
		fmt.Printf(" 📉 (暴跌)")
	} else {
		fmt.Printf(" 📊 (平稳)")
	}
	fmt.Println()
	
	fmt.Printf("  数据点数: %d\n", stats.DataPoints)
	fmt.Printf("  平均成交量: %.2f\n", stats.AverageVolume)
	fmt.Printf("  当前成交量: %.2f\n", stats.CurrentVolume)
}

// printReport 打印详细报告
func printReport(report market.PumpDetectionReport) {
	fmt.Println("\n=== 爆拉检测详细报告 ===")
	fmt.Printf("市场ID: %s\n", report.MarketID)
	fmt.Printf("时间: %s\n", report.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("警报级别: %s\n", report.AlertLevel)
	fmt.Printf("解释: %s\n", report.Explanation)
	fmt.Println()
	
	fmt.Println("详细指标:")
	fmt.Printf("  爆拉得分: %.3f/1.0\n", report.PumpScore)
	fmt.Printf("  置信度: %.3f/1.0\n", report.Confidence)
	fmt.Printf("  成交量异常: %.2fx\n", report.VolumeSpike)
	fmt.Printf("  买入压力: %.1f%%\n", report.BuyPressure*100)
	fmt.Printf("  价格变化: %.2f%%\n", report.PriceChange*100)
	fmt.Printf("  平均成交量: %.2f\n", report.AverageVolume)
	fmt.Printf("  当前成交量: %.2f\n", report.CurrentVolume)
	fmt.Printf("  数据点数: %d\n", report.DataPoints)
	fmt.Printf("  分析窗口: %s\n", report.WindowSize)
}

// demoRealTimeMonitoring 演示实时监控
func demoRealTimeMonitoring() {
	// 创建处理器
	config := market.DefaultConfig()
	processor := market.NewPumpDetectorProcessor(config)
	processor.Start()
	defer processor.Stop()

	// 启动警报监听
	go func() {
		for alert := range processor.GetAlerts() {
			log.Printf("🚨 爆拉警报! 市场: %s, 得分: %.2f, 成交量异常: %.2fx",
				alert.MarketID, alert.PumpScore, alert.VolumeSpike)
		}
	}()

	fmt.Println("实时监控已启动...")
	fmt.Println("等待市场数据...")
	
	// 模拟接收市场事件
	go func() {
		// 这里可以连接到实际的市场数据源
		// 目前只是演示
		time.Sleep(5 * time.Second)
		fmt.Println("(模拟: 接收到市场数据)")
	}()

	// 运行一段时间
	time.Sleep(10 * time.Second)
	fmt.Println("监控结束")
}

// 加权计算说明
func printWeightCalculation() {
	fmt.Println("\n=== 爆拉得分加权计算 ===")
	fmt.Println("公式: pump_score = Σ(指标得分 × 权重)")
	fmt.Println()
	
	weights := map[string]float64{
		"成交量异常 (volume_spike)": 0.30, // 30%
		"买入压力 (buy_pressure)":   0.25, // 25%
		"价格变化 (price_change)":   0.20, // 20%
		"交易不平衡 (trade_imbalance)": 0.15, // 15%
		"成交量一致性 (volume_consistency)": 0.10, // 10%
	}
	
	fmt.Println("权重分配:")
	totalWeight := 0.0
	for metric, weight := range weights {
		fmt.Printf("  %s: %.0f%%\n", metric, weight*100)
		totalWeight += weight
	}
	fmt.Printf("总权重: %.0f%%\n", totalWeight*100)
	
	fmt.Println("\n计算示例:")
	fmt.Println("  假设:")
	fmt.Println("    成交量异常得分: 0.9 × 30% = 0.27")
	fmt.Println("    买入压力得分: 0.8 × 25% = 0.20")
	fmt.Println("    价格变化得分: 0.7 × 20% = 0.14")
	fmt.Println("    交易不平衡得分: 0.6 × 15% = 0.09")
	fmt.Println("    成交量一致性得分: 0.8 × 10% = 0.08")
	fmt.Println("  总计: 0.27 + 0.20 + 0.14 + 0.09 + 0.08 = 0.78")
	fmt.Println("  爆拉得分: 0.78 (中等风险)")
}

func init() {
	// 在程序开始时打印标题
	fmt.Println("██████╗ ██╗   ██╗███╗   ███╗██████╗     ██████╗ ███████╗████████╗██████╗ ███████╗ ██████╗████████╗")
	fmt.Println("██╔══██╗██║   ██║████╗ ████║██╔══██╗    ██╔══██╗██╔════╝╚══██╔══╝██╔══██╗██╔════╝██╔════╝╚══██╔══╝")
	fmt.Println("██████╔╝██║   ██║██╔████╔██║██████╔╝    ██║  ██║█████╗     ██║   ██████╔╝█████╗  ██║        ██║   ")
	fmt.Println("██╔═══╝ ██║   ██║██║╚██╔╝██║██╔═══╝     ██║  ██║██╔══╝     ██║   ██╔══██╗██╔══╝  ██║        ██║   ")
	fmt.Println("██║     ╚██████╔╝██║ ╚═╝ ██║██║         ██████╔╝███████╗   ██║   ██║  ██║███████╗╚██████╗   ██║   ")
	fmt.Println("╚═╝      ╚═════╝ ╚═╝     ╚═╝╚═╝         ╚═════╝ ╚══════╝   ╚═╝   ╚═╝  ╚═╝╚══════╝ ╚═════╝   ╚═╝   ")
	fmt.Println()
}