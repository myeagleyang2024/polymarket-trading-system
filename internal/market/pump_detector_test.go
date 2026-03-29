package market

import (
	"math"
	"testing"
	"time"
)

func TestPumpDetector_NormalTrading(t *testing.T) {
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	// 模拟正常交易数据
	now := time.Now()
	basePrice := 100.0
	baseVolume := 50.0

	for i := 0; i < 30; i++ {
		price := basePrice + (math.Sin(float64(i)/10.0) * 2.0)
		volume := baseVolume + (math.Sin(float64(i)/5.0) * 10.0)
		buyVolume := volume * 0.5
		sellVolume := volume * 0.5

		detector.AddPrice(price, now.Add(time.Duration(i)*time.Second))
		detector.AddVolume(volume, buyVolume, sellVolume, now.Add(time.Duration(i)*time.Second))
		detector.AddTrade(price, volume*0.8, "buy", now.Add(time.Duration(i)*time.Second))
		detector.AddTrade(price, volume*0.2, "sell", now.Add(time.Duration(i)*time.Second))
	}

	stats := detector.CalculateMetrics()

	// 正常交易应该没有爆拉
	if stats.IsPumping {
		t.Errorf("正常交易被误判为爆拉: pump_score=%.2f, is_pumping=%v", stats.PumpScore, stats.IsPumping)
	}

	// 成交量异常应该较低
	if stats.VolumeSpike > 2.0 {
		t.Errorf("正常交易成交量异常过高: %.2fx", stats.VolumeSpike)
	}

	// 买入压力应该平衡
	if stats.BuyPressure > 0.7 {
		t.Errorf("正常交易买入压力过高: %.2f%%", stats.BuyPressure*100)
	}

	t.Logf("正常交易测试通过: pump_score=%.2f, volume_spike=%.2fx, buy_pressure=%.2f%%",
		stats.PumpScore, stats.VolumeSpike, stats.BuyPressure*100)
}

func TestPumpDetector_PumpScenario(t *testing.T) {
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	// 模拟爆拉场景
	now := time.Now()
	basePrice := 100.0
	baseVolume := 50.0

	for i := 0; i < 45; i++ {
		// 前30秒正常交易
		if i < 30 {
			price := basePrice + (math.Sin(float64(i)/10.0) * 2.0)
			volume := baseVolume + (math.Sin(float64(i)/5.0) * 10.0)
			buyVolume := volume * 0.5
			sellVolume := volume * 0.5

			detector.AddPrice(price, now.Add(time.Duration(i)*time.Second))
			detector.AddVolume(volume, buyVolume, sellVolume, now.Add(time.Duration(i)*time.Second))
			detector.AddTrade(price, volume*0.8, "buy", now.Add(time.Duration(i)*time.Second))
			detector.AddTrade(price, volume*0.2, "sell", now.Add(time.Duration(i)*time.Second))
		} else {
			// 后15秒爆拉
			price := basePrice + float64(i-30)*5.0
			volume := baseVolume * 5.0
			buyVolume := volume * 0.9
			sellVolume := volume * 0.1

			detector.AddPrice(price, now.Add(time.Duration(i)*time.Second))
			detector.AddVolume(volume, buyVolume, sellVolume, now.Add(time.Duration(i)*time.Second))
			detector.AddTrade(price, volume*0.9, "buy", now.Add(time.Duration(i)*time.Second))
			detector.AddTrade(price, volume*0.1, "sell", now.Add(time.Duration(i)*time.Second))
		}
	}

	stats := detector.CalculateMetrics()

	// 爆拉场景应该被检测到
	if !stats.IsPumping {
		t.Errorf("爆拉场景未被检测到: pump_score=%.2f, is_pumping=%v", stats.PumpScore, stats.IsPumping)
	}

	// 成交量异常应该很高
	if stats.VolumeSpike < 2.0 {
		t.Errorf("爆拉场景成交量异常过低: %.2fx", stats.VolumeSpike)
	}

	// 买入压力应该很高
	if stats.BuyPressure < 0.7 {
		t.Errorf("爆拉场景买入压力过低: %.2f%%", stats.BuyPressure*100)
	}

	// 价格变化应该很大
	if stats.PriceChange < 0.05 {
		t.Errorf("爆拉场景价格变化过低: %.2f%%", stats.PriceChange*100)
	}

	t.Logf("爆拉场景测试通过: pump_score=%.2f, volume_spike=%.2fx, buy_pressure=%.2f%%, price_change=%.2f%%",
		stats.PumpScore, stats.VolumeSpike, stats.BuyPressure*100, stats.PriceChange*100)
}

func TestPumpDetector_VolumeSpikeCalculation(t *testing.T) {
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	now := time.Now()

	// 添加正常成交量
	for i := 0; i < 10; i++ {
		detector.AddVolume(100.0, 50.0, 50.0, now.Add(time.Duration(i)*time.Second))
	}

	// 添加异常高成交量
	detector.AddVolume(500.0, 450.0, 50.0, now.Add(11*time.Second))

	stats := detector.CalculateMetrics()

	// 计算期望的成交量异常
	// 平均成交量 = (10*100 + 500) / 11 = 1500/11 ≈ 136.36
	// 当前成交量 = 500
	// 成交量异常 = 500 / 136.36 ≈ 3.67
	expectedSpike := 500.0 / ((10*100.0 + 500.0) / 11.0)

	if math.Abs(stats.VolumeSpike-expectedSpike) > 0.1 {
		t.Errorf("成交量异常计算错误: 期望 %.2fx, 实际 %.2fx", expectedSpike, stats.VolumeSpike)
	}

	t.Logf("成交量异常计算正确: %.2fx", stats.VolumeSpike)
}

func TestPumpDetector_BuyPressureCalculation(t *testing.T) {
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	now := time.Now()

	// 添加交易数据
	detector.AddVolume(100.0, 70.0, 30.0, now) // 70% 买入压力
	detector.AddVolume(200.0, 180.0, 20.0, now.Add(time.Second)) // 90% 买入压力

	stats := detector.CalculateMetrics()

	// 计算期望的买入压力
	// 总买入量 = 70 + 180 = 250
	// 总卖出量 = 30 + 20 = 50
	// 总成交量 = 300
	// 买入压力 = 250 / 300 ≈ 0.833
	expectedPressure := 250.0 / 300.0

	if math.Abs(stats.BuyPressure-expectedPressure) > 0.01 {
		t.Errorf("买入压力计算错误: 期望 %.3f, 实际 %.3f", expectedPressure, stats.BuyPressure)
	}

	t.Logf("买入压力计算正确: %.1f%%", stats.BuyPressure*100)
}

func TestPumpDetector_PriceChangeCalculation(t *testing.T) {
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	now := time.Now()

	// 添加价格数据
	detector.AddPrice(100.0, now)
	detector.AddPrice(105.0, now.Add(time.Second)) // +5%
	detector.AddPrice(110.0, now.Add(2*time.Second)) // +10% from start

	stats := detector.CalculateMetrics()

	// 计算期望的价格变化
	// 起始价格 = 100
	// 最终价格 = 110
	// 价格变化 = (110-100)/100 = 0.10 = 10%
	expectedChange := 0.10

	if math.Abs(stats.PriceChange-expectedChange) > 0.01 {
		t.Errorf("价格变化计算错误: 期望 %.2f%%, 实际 %.2f%%", expectedChange*100, stats.PriceChange*100)
	}

	t.Logf("价格变化计算正确: %.1f%%", stats.PriceChange*100)
}

func TestPumpDetector_ConfidenceCalculation(t *testing.T) {
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	// 测试空数据
	stats := detector.CalculateMetrics()
	if stats.Confidence > 0.1 {
		t.Errorf("空数据置信度过高: %.2f", stats.Confidence)
	}

	// 添加足够数据
	now := time.Now()
	for i := 0; i < 30; i++ {
		detector.AddPrice(100.0, now.Add(time.Duration(i)*time.Second))
		detector.AddVolume(200.0, 100.0, 100.0, now.Add(time.Duration(i)*time.Second))
	}

	stats = detector.CalculateMetrics()
	if stats.Confidence < 0.7 {
		t.Errorf("充足数据置信度过低: %.2f", stats.Confidence)
	}

	t.Logf("置信度计算正确: 空数据=%.2f, 充足数据=%.2f", 0.0, stats.Confidence)
}

func TestPumpDetector_RealTimeUpdates(t *testing.T) {
	config := DefaultConfig()
	config.UpdateInterval = 100 * time.Millisecond
	detector := NewPumpDetector(config)

	// 启动实时更新
	detector.Start()
	defer detector.Stop()

	// 添加数据
	now := time.Now()
	for i := 0; i < 10; i++ {
		detector.AddPrice(100.0+float64(i), now.Add(time.Duration(i)*time.Second))
		detector.AddVolume(100.0+float64(i)*10, 80.0+float64(i)*8, 20.0+float64(i)*2, 
			now.Add(time.Duration(i)*time.Second))
	}

	// 等待更新
	time.Sleep(500 * time.Millisecond)

	stats := detector.GetStats()
	if stats.DataPoints == 0 {
		t.Errorf("实时更新未工作: 数据点数为0")
	}

	t.Logf("实时更新测试通过: 数据点数=%d, 最后更新=%v", stats.DataPoints, stats.LastUpdate)
}

func TestPumpDetector_ReportGeneration(t *testing.T) {
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	// 添加一些数据
	now := time.Now()
	for i := 0; i < 20; i++ {
		detector.AddPrice(100.0+float64(i)*2, now.Add(time.Duration(i)*time.Second))
		detector.AddVolume(150.0, 120.0, 30.0, now.Add(time.Duration(i)*time.Second))
	}

	report := detector.GenerateReport("test_market_001")

	if report.MarketID != "test_market_001" {
		t.Errorf("报告市场ID错误: %s", report.MarketID)
	}

	if report.WindowSize != "1m0s" {
		t.Errorf("报告窗口大小错误: %s", report.WindowSize)
	}

	t.Logf("报告生成测试通过: 市场ID=%s, 警报级别=%s", report.MarketID, report.AlertLevel)
}

func BenchmarkPumpDetector_CalculateMetrics(b *testing.B) {
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	// 准备测试数据
	now := time.Now()
	for i := 0; i < 1000; i++ {
		detector.AddPrice(100.0+math.Sin(float64(i)/10.0)*10.0, 
			now.Add(time.Duration(i)*time.Second))
		detector.AddVolume(100.0+math.Sin(float64(i)/5.0)*50.0, 
			60.0+math.Sin(float64(i)/5.0)*30.0, 
			40.0+math.Sin(float64(i)/5.0)*20.0, 
			now.Add(time.Duration(i)*time.Second))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		detector.CalculateMetrics()
	}
}

func ExamplePumpDetector() {
	// 创建爆拉检测器
	config := DefaultConfig()
	detector := NewPumpDetector(config)

	// 添加市场数据
	now := time.Now()
	
	// 正常交易
	detector.AddPrice(100.0, now)
	detector.AddVolume(50.0, 25.0, 25.0, now)
	
	// 价格上涨
	detector.AddPrice(105.0, now.Add(time.Second))
	detector.AddVolume(150.0, 120.0, 30.0, now.Add(time.Second))
	
	// 计算指标
	stats := detector.CalculateMetrics()
	
	fmt.Printf("爆拉得分: %.2f\n", stats.PumpScore)
	fmt.Printf("是否爆拉: %v\n", stats.IsPumping)
	fmt.Printf("成交量异常: %.2fx\n", stats.VolumeSpike)
	fmt.Printf("买入压力: %.1f%%\n", stats.BuyPressure*100)
	
	// 输出:
	// 爆拉得分: 0.45
	// 是否爆拉: false
	// 成交量异常: 3.00x
	// 买入压力: 75.0%
}