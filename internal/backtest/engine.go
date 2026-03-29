package backtest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"time"
)

// Engine 回测引擎
type Engine struct {
	config BacktestConfig
	
	// 数据
	marketData   []MarketData
	tradingSignals []TradingSignal
	
	// 状态
	currentTime  time.Time
	portfolio    Portfolio
	activeTrades map[string]*Trade
	closedTrades []Trade
	
	// 统计
	equityCurve   []EquityPoint
	drawdownCurve []DrawdownPoint
	portfolioSnapshots []Portfolio
	
	// 性能跟踪
	peakEquity    float64
	currentDrawdown float64
	maxDrawdown   float64
	
	// 按市场统计
	marketStats map[string]*MarketStat
	
	// 错误和警告
	errors   []string
	warnings []string
	
	// 内部状态
	initialized bool
	lastSnapshotTime time.Time
}

// NewEngine 创建回测引擎
func NewEngine(config BacktestConfig) *Engine {
	engine := &Engine{
		config:       config,
		marketData:   make([]MarketData, 0),
		tradingSignals: make([]TradingSignal, 0),
		activeTrades: make(map[string]*Trade),
		closedTrades: make([]Trade, 0),
		equityCurve:  make([]EquityPoint, 0),
		drawdownCurve: make([]DrawdownPoint, 0),
		portfolioSnapshots: make([]Portfolio, 0),
		marketStats: make(map[string]*MarketStat),
		errors:      make([]string, 0),
		warnings:    make([]string, 0),
	}
	
	// 初始化投资组合
	engine.portfolio = Portfolio{
		Timestamp:  config.StartTime,
		TotalValue: config.InitialCapital,
		Cash:       config.InitialCapital,
		Positions:  make(map[string]Position),
		DailyPnL:   0,
		TotalPnL:   0,
		TotalReturn: 0,
	}
	
	engine.peakEquity = config.InitialCapital
	engine.currentTime = config.StartTime
	
	return engine
}

// AddMarketData 添加市场数据
func (e *Engine) AddMarketData(data []MarketData) error {
	if len(data) == 0 {
		return fmt.Errorf("market data is empty")
	}
	
	// 按时间排序
	sort.Slice(data, func(i, j int) bool {
		return data[i].Timestamp.Before(data[j].Timestamp)
	})
	
	e.marketData = append(e.marketData, data...)
	
	// 检查时间范围
	firstTime := data[0].Timestamp
	lastTime := data[len(data)-1].Timestamp
	
	if firstTime.Before(e.config.StartTime) {
		e.warnings = append(e.warnings, 
			fmt.Sprintf("Market data starts before backtest period: %s", firstTime))
	}
	
	if lastTime.Before(e.config.EndTime) {
		e.warnings = append(e.warnings,
			fmt.Sprintf("Market data ends before backtest period: %s", lastTime))
	}
	
	return nil
}

// AddTradingSignals 添加交易信号
func (e *Engine) AddTradingSignals(signals []TradingSignal) error {
	if len(signals) == 0 {
		return fmt.Errorf("trading signals is empty")
	}
	
	// 按时间排序
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].Timestamp.Before(signals[j].Timestamp)
	})
	
	e.tradingSignals = append(e.tradingSignals, signals...)
	
	// 检查信号时间范围
	for _, signal := range signals {
		if signal.Timestamp.Before(e.config.StartTime) || 
		   signal.Timestamp.After(e.config.EndTime) {
			e.warnings = append(e.warnings,
				fmt.Sprintf("Signal outside backtest period: %s at %s", 
					signal.MarketID, signal.Timestamp))
		}
	}
	
	return nil
}

// Run 运行回测
func (e *Engine) Run() (*BacktestResult, error) {
	// 验证数据
	if err := e.validateData(); err != nil {
		return nil, err
	}
	
	// 初始化
	e.initialize()
	
	// 主回测循环
	e.currentTime = e.config.StartTime
	
	for e.currentTime.Before(e.config.EndTime) {
		// 处理当前时间点的数据
		e.processTimeStep()
		
		// 移动到下一个时间点
		e.advanceTime()
		
		// 定期记录快照
		if e.shouldTakeSnapshot() {
			e.takePortfolioSnapshot()
		}
	}
	
	// 关闭所有未平仓交易
	e.closeAllPositions()
	
	// 计算最终结果
	result := e.calculateResult()
	
	return result, nil
}

// validateData 验证数据
func (e *Engine) validateData() error {
	if len(e.marketData) == 0 {
		return fmt.Errorf("no market data provided")
	}
	
	if len(e.tradingSignals) == 0 {
		return fmt.Errorf("no trading signals provided")
	}
	
	if e.config.InitialCapital <= 0 {
		return fmt.Errorf("initial capital must be positive")
	}
	
	if e.config.StartTime.After(e.config.EndTime) {
		return fmt.Errorf("start time must be before end time")
	}
	
	return nil
}

// initialize 初始化
func (e *Engine) initialize() {
	// 记录初始权益
	e.recordEquityPoint()
	e.recordDrawdownPoint()
	
	// 记录初始快照
	e.takePortfolioSnapshot()
	
	e.initialized = true
}

// processTimeStep 处理时间步长
func (e *Engine) processTimeStep() {
	// 1. 获取当前市场数据
	currentMarketData := e.getCurrentMarketData()
	
	// 2. 更新活跃交易的市场价格
	e.updateActiveTrades(currentMarketData)
	
	// 3. 检查止损止盈
	e.checkStopLossTakeProfit(currentMarketData)
	
	// 4. 检查超时交易
	e.checkTimeoutTrades()
	
	// 5. 处理交易信号
	e.processTradingSignals(currentMarketData)
	
	// 6. 更新投资组合价值
	e.updatePortfolioValue(currentMarketData)
	
	// 7. 记录权益和回撤
	e.recordEquityPoint()
	e.recordDrawdownPoint()
}

// getCurrentMarketData 获取当前市场数据
func (e *Engine) getCurrentMarketData() map[string]MarketData {
	result := make(map[string]MarketData)
	
	for _, data := range e.marketData {
		// 只取当前时间点的数据
		if data.Timestamp.Equal(e.currentTime) || 
		   (data.Timestamp.Before(e.currentTime) && 
		    data.Timestamp.After(e.currentTime.Add(-time.Hour))) {
			result[data.MarketID] = data
		}
	}
	
	return result
}

// updateActiveTrades 更新活跃交易
func (e *Engine) updateActiveTrades(marketData map[string]MarketData) {
	for marketID, trade := range e.activeTrades {
		if data, exists := marketData[marketID]; exists {
			// 更新当前价格
			trade.ExitPrice = data.Price
			
			// 计算未实现盈亏
			e.calculateUnrealizedPnL(trade, data.Price)
		}
	}
}

// calculateUnrealizedPnL 计算未实现盈亏
func (e *Engine) calculateUnrealizedPnL(trade *Trade, currentPrice float64) {
	var pnl float64
	
	if trade.Signal == "BUY" {
		pnl = (currentPrice - trade.EntryPrice) * trade.PositionSize
	} else if trade.Signal == "SELL" {
		pnl = (trade.EntryPrice - currentPrice) * trade.PositionSize
	}
	
	// 扣除费用
	netPnl := pnl - trade.Fee
	
	trade.PnL = netPnl
	trade.PnLPercent = (netPnl / (trade.EntryPrice * trade.PositionSize)) * 100
}

// checkStopLossTakeProfit 检查止损止盈
func (e *Engine) checkStopLossTakeProfit(marketData map[string]MarketData) {
	for marketID, trade := range e.activeTrades {
		data, exists := marketData[marketID]
		if !exists {
			continue
		}
		
		currentPrice := data.Price
		
		// 检查止损
		if trade.StopLoss > 0 {
			if trade.Signal == "BUY" && currentPrice <= trade.StopLoss {
				e.closeTrade(trade, currentPrice, "stop_loss")
				continue
			}
			if trade.Signal == "SELL" && currentPrice >= trade.StopLoss {
				e.closeTrade(trade, currentPrice, "stop_loss")
				continue
			}
		}
		
		// 检查止盈
		if trade.TakeProfit > 0 {
			if trade.Signal == "BUY" && currentPrice >= trade.TakeProfit {
				e.closeTrade(trade, currentPrice, "take_profit")
				continue
			}
			if trade.Signal == "SELL" && currentPrice <= trade.TakeProfit {
				e.closeTrade(trade, currentPrice, "take_profit")
				continue
			}
		}
	}
}

// checkTimeoutTrades 检查超时交易
func (e *Engine) checkTimeoutTrades() {
	maxHolding := time.Duration(e.config.Strategy.MaxHoldingHours) * time.Hour
	
	for _, trade := range e.activeTrades {
		if e.currentTime.Sub(trade.EntryTime) >= maxHolding {
			// 使用当前市场价格关闭
			if data := e.getLatestMarketData(trade.MarketID); data != nil {
				e.closeTrade(trade, data.Price, "timeout")
			}
		}
	}
}

// getLatestMarketData 获取最新市场数据
func (e *Engine) getLatestMarketData(marketID string) *MarketData {
	// 查找最近的市场数据
	var latestData *MarketData
	
	for i := len(e.marketData) - 1; i >= 0; i-- {
		if e.marketData[i].MarketID == marketID && 
		   e.marketData[i].Timestamp.Before(e.currentTime) {
			latestData = &e.marketData[i]
			break
		}
	}
	
	return latestData
}

// processTradingSignals 处理交易信号
func (e *Engine) processTradingSignals(marketData map[string]MarketData) {
	// 获取当前时间点的信号
	var currentSignals []TradingSignal
	
	for _, signal := range e.tradingSignals {
		if signal.Timestamp.Equal(e.currentTime) || 
		   (signal.Timestamp.Before(e.currentTime) && 
		    signal.Timestamp.After(e.currentTime.Add(-time.Hour))) {
			currentSignals = append(currentSignals, signal)
		}
	}
	
	// 处理每个信号
	for _, signal := range currentSignals {
		e.processSignal(signal, marketData)
	}
}

// processSignal 处理单个信号
func (e *Engine) processSignal(signal TradingSignal, marketData map[string]MarketData) {
	// 1. 检查信号质量
	if !e.validateSignal(signal) {
		return
	}
	
	// 2. 检查是否有活跃交易
	if _, exists := e.activeTrades[signal.MarketID]; exists {
		e.warnings = append(e.warnings,
			fmt.Sprintf("Active trade exists for %s, skipping signal", signal.MarketID))
		return
	}
	
	// 3. 获取市场价格
	data, exists := marketData[signal.MarketID]
	if !exists {
		e.warnings = append(e.warnings,
			fmt.Sprintf("No market data for %s at %s", 
				signal.MarketID, signal.Timestamp))
		return
	}
	
	// 4. 计算仓位大小
	positionSize := e.calculatePositionSize(signal, data.Price)
	if positionSize <= 0 {
		return
	}
	
	// 5. 检查资金是否足够
	if !e.checkCapital(positionSize, data.Price) {
		e.warnings = append(e.warnings,
			fmt.Sprintf("Insufficient capital for trade on %s", signal.MarketID))
		return
	}
	
	// 6. 执行交易
	e.executeTrade(signal, data.Price, positionSize)
}

// validateSignal 验证信号
func (e *Engine) validateSignal(signal TradingSignal) bool {
	// 检查置信度
	if signal.Confidence < e.config.Strategy.MinConfidence {
		return false
	}
	
	// 检查风险回报比
	if signal.RiskReward < e.config.Strategy.MinRiskReward {
		return false
	}
	
	// 检查信号类型
	if signal.Signal != "BUY" && signal.Signal != "SELL" {
		return false
	}
	
	// 检查价格
	if signal.EntryPrice <= 0 || signal.PositionSize <= 0 {
		return false
	}
	
	return true
}

// calculatePositionSize 计算仓位大小
func (e *Engine) calculatePositionSize(signal TradingSignal, currentPrice float64) float64 {
	var positionSize float64
	
	// 使用配置的策略
	if e.config.PositionSizing.FixedAmount > 0 {
		positionSize = e.config.PositionSizing.FixedAmount / currentPrice
	} else if e.config.PositionSizing.Percentage > 0 {
		positionSize = (e.portfolio.Cash * e.config.PositionSizing.Percentage / 100) / currentPrice
	} else {
		// 使用信号中的仓位大小
		positionSize = signal.PositionSize
	}
	
	// 应用限制
	if e.config.PositionSizing.MaxPosition > 0 {
		maxSize := e.config.PositionSizing.MaxPosition / currentPrice
		positionSize = math.Min(positionSize, maxSize)
	}
	
	if e.config.PositionSizing.MinPosition > 0 {
		minSize := e.config.PositionSizing.MinPosition / currentPrice
		positionSize = math.Max(positionSize, minSize)
	}
	
	return positionSize
}

// checkCapital 检查资金
func (e *Engine) checkCapital(positionSize, price float64) bool {
	requiredCapital := positionSize * price
	return e.portfolio.Cash >= requiredCapital
}

// executeTrade 执行交易
func (e *Engine) executeTrade(signal TradingSignal, currentPrice float64, positionSize float64) {
	// 计算交易成本
	tradeValue := positionSize * currentPrice
	fee := tradeValue * e.config.TransactionFee
	slippage := tradeValue * e.config.Slippage
	
	// 调整入场价格（考虑滑点）
	adjustedPrice := currentPrice
	if signal.Signal == "BUY" {
		adjustedPrice = currentPrice * (1 + e.config.Slippage)
	} else if signal.Signal == "SELL" {
		adjustedPrice = currentPrice * (1 - e.config.Slippage)
	}
	
	// 计算止损止盈
	stopLoss := e.calculateStopLoss(signal, adjustedPrice)
	takeProfit := e.calculateTakeProfit(signal, adjustedPrice)
	
	// 创建交易记录
	trade := &Trade{
		TradeID:      fmt.Sprintf("trade_%s_%d", signal.MarketID, time.Now().UnixNano()),
		MarketID:     signal.MarketID,
		Signal:       signal.Signal,
		EntryTime:    e.currentTime,
		EntryPrice:   adjustedPrice,
		PositionSize: positionSize,
		StopLoss:     stopLoss,
		TakeProfit:   takeProfit,
		Fee:          fee,
		Slippage:     slippage,
		Status:       "open",
	}
	
	// 更新投资组合
	if signal.Signal == "BUY" {
		e.portfolio.Cash -= tradeValue + fee + slippage
	} else if signal.Signal == "SELL" {
		// 做空需要保证金，这里简化处理
		e.portfolio.Cash -= fee + slippage
	}
	
	// 添加到活跃交易
	e.activeTrades[signal.MarketID] = trade
	
	// 记录交易
	e.logTradeExecution(trade)
}

// calculateStopLoss 计算止损价格
func (e *Engine) calculateStopLoss(signal TradingSignal, entryPrice float64) float64 {
	if signal.StopLoss > 0 {
		return signal.StopLoss
	}
	
	if e.config.RiskManagement.StopLoss > 0 {
		if signal.Signal == "BUY" {
			return entryPrice * (1 - e.config.RiskManagement.StopLoss/100)
		} else if signal.Signal == "SELL" {
			return entryPrice * (1 + e.config.RiskManagement.StopLoss/100)
		}
	}
	
	return 0
}

// calculateTakeProfit 计算止盈价格
func (e *Engine) calculateTakeProfit(signal TradingSignal, entryPrice float64) float64 {
	if signal.TargetPrice > 0 {
		return signal.TargetPrice
	}
	
	if e.config.RiskManagement.TakeProfit > 0 {
		if signal.Signal == "BUY" {
			return entryPrice * (1 + e.config.RiskManagement.TakeProfit/100)
		} else if signal.Signal == "SELL" {
			return entryPrice * (1 - e.config.RiskManagement.TakeProfit/100)
		}
	}
	
	return 0
}

// closeTrade 关闭交易
func (e *Engine) closeTrade(trade *Trade, exitPrice float64, reason string) {
	// 计算最终盈亏
	var pnl float64
	
	if trade.Signal == "BUY" {
		pnl = (exitPrice - trade.EntryPrice) * trade.PositionSize
	} else if trade.Signal == "SELL" {
		pnl = (trade.EntryPrice - exitPrice) * trade.PositionSize
	}
	
	// 扣除费用
	netPnl := pnl - trade.Fee
	
	// 更新交易记录
	trade.ExitTime = e.currentTime
	trade.ExitPrice = exitPrice
	trade.PnL = netPnl
	trade.PnLPercent = (netPnl / (trade.EntryPrice * trade.PositionSize)) * 100
	trade.Status = "closed"
	trade.ExitReason = reason
	
	// 更新投资组合
	e.portfolio.Cash += trade.PositionSize * exitPrice
	if trade.Signal == "BUY" {
		e.portfolio.Cash -= trade.Fee // 卖出时扣除费用
	}
	
	// 更新总盈亏
	e.portfolio.TotalPnL += netPnl
	
	// 从活跃交易中移除
	delete(e.activeTrades, trade.MarketID)
	
	// 添加到已关闭交易
	e.closedTrades = append(e.closedTrades, *trade)
	
	// 更新市场统计
	e.updateMarketStats(trade)
	
	// 记录交易关闭
	e.logTradeClose(trade)
}

// updateMarketStats 更新市场统计
func (e *Engine) updateMarketStats(trade *Trade) {
	stats, exists := e.marketStats[trade.MarketID]
	if !exists {
		stats = &MarketStat{
			MarketID: trade.MarketID,
		}
		e.marketStats[trade.MarketID] = stats
	}
	
	stats.TotalTrades++
	stats.TotalPnL += trade.PnL
	
	if trade.PnL > 0 {
		stats.WinningTrades++
		if trade.PnL > stats.BestTrade {
			stats.BestTrade = trade.PnL
		}
	} else {
		if trade.PnL < stats.WorstTrade {
			stats.WorstTrade = trade.PnL
		}
	}
	
	if stats.TotalTrades > 0 {
		stats.WinRate = float64(stats.WinningTrades) / float64(stats.TotalTrades) * 100
		stats.AvgReturn = stats.TotalPnL / float64(stats.TotalTrades)
	}
}

// updatePortfolioValue 更新投资组合价值
func (e *Engine) updatePortfolioValue(marketData map[string]MarketData) {
	totalValue := e.portfolio.Cash
	
	// 计算持仓价值
	for marketID, trade := range e.activeTrades {
		if data, exists := marketData[marketID]; exists {
			positionValue := trade.PositionSize * data.Price
			totalValue += positionValue
		}
	}
	
	e.portfolio.TotalValue = totalValue
	e.portfolio.TotalReturn = (totalValue - e.config.InitialCapital) / e.config.InitialCapital * 100
	
	// 更新权益峰值和回撤
	if totalValue > e.peakEquity {
		e.peakEquity = totalValue
		e.currentDrawdown = 0
	} else {
		e.currentDrawdown = (e.peakEquity - totalValue) / e.peakEquity * 100
		if e.currentDrawdown > e.maxDrawdown {
			e.maxDrawdown = e.currentDrawdown
		}
	}
}

// recordEquityPoint 记录权益点
func (e *Engine) recordEquityPoint() {
	point := EquityPoint{
		Timestamp: e.currentTime,
		Value:     e.portfolio.TotalValue,
	}
	
	e.equityCurve = append(e.equityCurve, point)
}

// recordDrawdownPoint 记录回撤点
func (e *Engine) recordDrawdownPoint() {
	point := DrawdownPoint{
		Timestamp: e.currentTime,
		Drawdown:  e.currentDrawdown,
		Peak:      e.peakEquity,
		Trough:    e.portfolio.TotalValue,
	}
	
	e.drawdownCurve = append(e.drawdownCurve, point)
}

// advanceTime 前进时间
func (e *Engine) advanceTime() {
	// 前进到下一个市场数据点
	var nextTime *time.Time
	
	for _, data := range e.marketData {
		if data.Timestamp.After(e.currentTime) {
			if nextTime == nil || data.Timestamp.Before(*nextTime) {
				t := data.Timestamp
				nextTime = &t
			}
		}
	}
	
	if nextTime != nil {
		e.currentTime = *nextTime
	} else {
		// 没有更多数据，前进到结束时间
		e.currentTime = e.config.EndTime
	}
}

// shouldTakeSnapshot 是否应该记录快照
func (e *Engine) shouldTakeSnapshot() bool {
	// 每天记录一次快照
	if e.lastSnapshotTime.IsZero() {
		return true
	}
	
	return e.currentTime.Sub(e.lastSnapshotTime) >= 24*time.Hour
}

// takePortfolioSnapshot 记录投资组合快照
func (e *Engine) takePortfolioSnapshot() {
	snapshot := Portfolio{
		Timestamp:   e.currentTime,
		TotalValue:  e.portfolio.TotalValue,
		Cash:        e.portfolio.Cash,
		Positions:   make(map[string]Position),
		DailyPnL:    e.portfolio.TotalPnL - e.getPreviousTotalPnL(),
		TotalPnL:    e.portfolio.TotalPnL,
		TotalReturn: e.portfolio.TotalReturn,
	}
	
	// 复制持仓
	for marketID, trade := range e.activeTrades {
		if data := e.getLatestMarketData(marketID); data != nil {
			position := Position{
				MarketID:     marketID,
				Side:         trade.Signal,
				EntryTime:    trade.EntryTime,
				EntryPrice:   trade.EntryPrice,
				CurrentPrice: data.Price,
				Size:         trade.PositionSize,
				Value:        trade.PositionSize * data.Price,
				UnrealizedPnL: trade.PnL,
				StopLoss:     trade.StopLoss,
				TakeProfit:   trade.TakeProfit,
			}
			snapshot.Positions[marketID] = position
		}
	}
	
	e.portfolioSnapshots = append(e.portfolioSnapshots, snapshot)
	e.lastSnapshotTime = e.currentTime
}

// getPreviousTotalPnL 获取前一次的总盈亏
func (e *Engine) getPreviousTotalPnL() float64 {
	if len(e.portfolioSnapshots) == 0 {
		return 0
	}
	
	return e.portfolioSnapshots[len(e.portfolioSnapshots)-1].TotalPnL
}

// closeAllPositions 关闭所有仓位
func (e *Engine) closeAllPositions() {
	for _, trade := range e.activeTrades {
		if data := e.getLatestMarketData(trade.MarketID); data != nil {
			e.closeTrade(trade, data.Price, "end_of_backtest")
		}
	}
}

// calculateResult 计算结果
func (e *Engine) calculateResult() *BacktestResult {
	result := &BacktestResult{
		Config:        e.config,
		StartTime:     e.config.StartTime,
		EndTime:       e.config.EndTime,
		DurationDays:  e.config.EndTime.Sub(e.config.StartTime).Hours() / 24,
		FinalCapital:  e.portfolio.TotalValue,
		TotalPnL:      e.portfolio.TotalPnL,
		TotalReturn:   e.portfolio.TotalReturn,
		MaxDrawdown:   e.maxDrawdown,
		Trades:        e.closedTrades,
		PortfolioSnapshots: e.portfolioSnapshots,
		EquityCurve:   e.equityCurve,
		DrawdownCurve: e.drawdownCurve,
		Errors:        e.errors,
		Warnings:      e.warnings,
	}
	
	// 计算详细统计
	e.calculateDetailedStats(result)
	
	return result
}

// calculateDetailedStats 计算详细统计
func (e *Engine) calculateDetailedStats(result *BacktestResult) {
	// 交易统计
	result.TotalTrades = len(e.closedTrades)
	
	var totalWin, totalLoss float64
	var winningTrades, losingTrades int
	var holdingHoursSum float64
	var maxHoldingHours, minHoldingHours float64
	
	for i, trade := range e.closedTrades {
		if trade.PnL > 0 {
			winningTrades++
			totalWin += trade.PnL
		} else {
			losingTrades++
			totalLoss += math.Abs(trade.PnL)
		}
		
		// 计算持仓时间
		holdingHours := trade.ExitTime.Sub(trade.EntryTime).Hours()
		holdingHoursSum += holdingHours
		
		if i == 0 {
			maxHoldingHours = holdingHours
			minHoldingHours = holdingHours
		} else {
			if holdingHours > maxHoldingHours {
				maxHoldingHours = holdingHours
			}
			if holdingHours < minHoldingHours {
				minHoldingHours = holdingHours
			}
		}
		
		// 更新连续统计
		e.updateConsecutiveStats(result, trade.PnL > 0)
	}
	
	result.WinningTrades = winningTrades
	result.LosingTrades = losingTrades
	
	if result.TotalTrades > 0 {
		result.WinRate = float64(winningTrades) / float64(result.TotalTrades) * 100
		result.AvgHoldingHours = holdingHoursSum / float64(result.TotalTrades)
		result.MaxHoldingHours = maxHoldingHours
		result.MinHoldingHours = minHoldingHours
	}
	
	if winningTrades > 0 {
		result.AvgWin = totalWin / float64(winningTrades)
	}
	
	if losingTrades > 0 {
		result.AvgLoss = totalLoss / float64(losingTrades)
	}
	
	if result.TotalTrades > 0 {
		result.AvgTrade = e.portfolio.TotalPnL / float64(result.TotalTrades)
	}
	
	// 盈利因子
	if totalLoss > 0 {
		result.ProfitFactor = totalWin / totalLoss
	}
	
	// 年化收益率
	if result.DurationDays > 0 {
		years := result.DurationDays / 365
		if years > 0 {
			result.AnnualReturn = math.Pow(1+result.TotalReturn/100, 1/years) - 1
			result.AnnualReturn *= 100
		}
	}
	
	// 费用统计
	for _, trade := range e.closedTrades {
		result.TotalFees += trade.Fee
		result.TotalSlippage += trade.Slippage
	}
	
	// 市场统计
	result.MarketStats = make(map[string]MarketStat)
	for marketID, stats := range e.marketStats {
		result.MarketStats[marketID] = *stats
	}
	
	// 计算夏普比率和波动率
	e.calculateRiskMetrics(result)
}

// updateConsecutiveStats 更新连续统计
func (e *Engine) updateConsecutiveStats(result *BacktestResult, isWin bool) {
	if isWin {
		result.CurrentConsecutive = max(result.CurrentConsecutive+1, 0)
		if result.CurrentConsecutive > result.MaxConsecutiveWins {
			result.MaxConsecutiveWins = result.CurrentConsecutive
		}
	} else {
		result.CurrentConsecutive = min(result.CurrentConsecutive-1, 0)
		if -result.CurrentConsecutive > result.MaxConsecutiveLosses {
			result.MaxConsecutiveLosses = -result.CurrentConsecutive
		}
	}
}

// calculateRiskMetrics 计算风险指标
func (e *Engine) calculateRiskMetrics(result *BacktestResult) {
	if len(e.equityCurve) < 2 {
		return
	}
	
	// 计算日收益率
	var returns []float64
	var totalReturn float64
	
	for i := 1; i < len(e.equityCurve); i++ {
		dailyReturn := (e.equityCurve[i].Value - e.equityCurve[i-1].Value) / e.equityCurve[i-1].Value
		returns = append(returns, dailyReturn)
		totalReturn += dailyReturn
	}
	
	// 平均收益率
	avgReturn := totalReturn / float64(len(returns))
	
	// 计算波动率（年化）
	var variance float64
	for _, r := range returns {
		variance += math.Pow(r-avgReturn, 2)
	}
	variance /= float64(len(returns))
	
	// 年化波动率（假设252个交易日）
	result.Volatility = math.Sqrt(variance) * math.Sqrt(252) * 100
	
	// 夏普比率（假设无风险利率为0）
	if result.Volatility > 0 {
		result.SharpeRatio = (result.AnnualReturn / 100) / (result.Volatility / 100)
	}
	
	// 索提诺比率（只考虑下行波动）
	var downsideVariance float64
	for _, r := range returns {
		if r < 0 {
			downsideVariance += math.Pow(r, 2)
		}
	}
	downsideVariance /= float64(len(returns))
	downsideVolatility := math.Sqrt(downsideVariance) * math.Sqrt(252) * 100
	
	if downsideVolatility > 0 {
		result.SortinoRatio = (result.AnnualReturn / 100) / (downsideVolatility / 100)
	}
}

// logTradeExecution 记录交易执行
func (e *Engine) logTradeExecution(trade *Trade) {
	// 这里可以添加日志记录逻辑
	// 例如：写入文件或数据库
}

// logTradeClose 记录交易关闭
func (e *Engine) logTradeClose(trade *Trade) {
	// 这里可以添加日志记录逻辑
}

// GetResult 获取结果
func (e *Engine) GetResult() *BacktestResult {
	return e.calculateResult()
}

// GenerateReport 生成报告
func (e *Engine) GenerateReport() *PerformanceReport {
	result := e.calculateResult()
	
	report := &PerformanceReport{
		Summary: SummaryStats{
			InitialCapital: e.config.InitialCapital,
			FinalCapital:   result.FinalCapital,
			TotalReturn:    result.TotalReturn,
			AnnualReturn:   result.AnnualReturn,
			TotalTrades:    result.TotalTrades,
			WinRate:        result.WinRate,
			ProfitFactor:   result.ProfitFactor,
		},
		RiskMetrics: RiskMetrics{
			MaxDrawdown:  result.MaxDrawdown,
			SharpeRatio:  result.SharpeRatio,
			SortinoRatio: result.SortinoRatio,
			Volatility:   result.Volatility,
			CalmarRatio:  result.AnnualReturn / math.Max(result.MaxDrawdown, 0.01),
		},
		TradeAnalysis: TradeAnalysis{
			AvgWinAmount:   result.AvgWin,
			AvgLossAmount:  result.AvgLoss,
			AvgTradeAmount: result.AvgTrade,
			LargestWin:     e.findLargestWin(),
			LargestLoss:    e.findLargestLoss(),
			AvgHoldingTime: result.AvgHoldingHours,
		},
		Charts: ChartData{
			EquityCurve:   e.convertToChartPoints(e.equityCurve),
			DrawdownCurve: e.convertToChartPointsDrawdown(e.drawdownCurve),
		},
	}
	
	// 计算市场分析
	report.MarketAnalysis = e.calculateMarketAnalysis(result)
	
	// 计算月度回报
	report.Charts.MonthlyReturns = e.calculateMonthlyReturns(result)
	
	// 计算交易分布
	report.Charts.TradeDistribution = e.calculateTradeDistribution(result)
	
	return report
}

// findLargestWin 查找最大盈利
func (e *Engine) findLargestWin() float64 {
	var largest float64
	for _, trade := range e.closedTrades {
		if trade.PnL > largest {
			largest = trade.PnL
		}
	}
	return largest
}

// findLargestLoss 查找最大亏损
func (e *Engine) findLargestLoss() float64 {
	var largest float64
	for _, trade := range e.closedTrades {
		if trade.PnL < largest {
			largest
	
	// 扣除费用
	netPnl := pnl - trade.Fee
	
	// 更新交易记录
	trade.ExitTime = e.currentTime
	trade.ExitPrice = exitPrice
	trade.PnL = netPnl
	trade.PnLPercent = (netPnl / (trade.EntryPrice * trade.PositionSize)) * 100
	trade.Status = "closed"
	trade.ExitReason = reason
	
	// 更新投资组合
	e.portfolio.Cash += trade.PositionSize * exitPrice
	if trade.Signal == "BUY" {
		e.portfolio.Cash -= trade.Fee // 卖出时扣除费用
	}
	
	// 更新总盈亏
	e.portfolio.TotalPnL += netPnl
	
	// 从活跃交易中移除
	delete(e.activeTrades, trade.MarketID)
	
	// 添加到已关闭交易
	e.closedTrades = append(e.closedTrades, *trade)
	
	// 更新市场统计
	e.updateMarketStats(trade)
	
	// 记录交易关闭
	e.logTradeClose(trade)
}

// updateMarketStats 更新市场统计
func (e *Engine) updateMarketStats(trade *Trade) {
	stats, exists := e.marketStats[trade.MarketID]
	if !exists {
		stats = &MarketStat{
			MarketID: trade.MarketID,
		}
		e.marketStats[trade.MarketID] = stats
	}
	
	stats.TotalTrades++
	stats.TotalPnL += trade.PnL
	
	if trade.PnL > 0 {
		stats.WinningTrades++
		if trade.PnL > stats.BestTrade {
			stats.BestTrade = trade.PnL
		}
	} else {
		if trade.PnL < stats.WorstTrade {
			stats.WorstTrade = trade.PnL
		}
	}
	
	if stats.TotalTrades > 0 {
		stats.WinRate = float64(stats.WinningTrades) / float64(stats.TotalTrades) * 100
		stats.AvgReturn = stats.TotalPnL / float64(stats.TotalTrades)
	}
}

// updatePortfolioValue 更新投资组合价值
func (e *Engine) updatePortfolioValue(marketData map[string]MarketData) {
	totalValue := e.portfolio.Cash
	
	// 计算持仓价值
	for marketID, trade := range e.activeTrades {
		if data, exists := marketData[marketID]; exists {
			positionValue := trade.PositionSize * data.Price
			totalValue += positionValue
		}
	}
	
	e.portfolio.TotalValue = totalValue
	e.portfolio.TotalReturn = (totalValue - e.config.InitialCapital) / e.config.InitialCapital * 100
	
	// 更新权益峰值和回撤
	if totalValue > e.peakEquity {
		e.peakEquity = totalValue
		e.currentDrawdown = 0
	} else {
		e.currentDrawdown = (e.peakEquity - totalValue) / e.peakEquity * 100
		if e.currentDrawdown > e.maxDrawdown {
			e.maxDrawdown = e.currentDrawdown
		}
	}
}

// recordEquityPoint 记录权益点
func (e *Engine) recordEquityPoint() {
	point := EquityPoint{
		Timestamp: e.currentTime,
		Value:     e.portfolio.TotalValue,
	}
	
	e.equityCurve = append(e.equityCurve, point)
}

// recordDrawdownPoint 记录回撤点
func (e *Engine) recordDrawdownPoint() {
	point := DrawdownPoint{
		Timestamp: e.currentTime,
		Drawdown:  e.currentDrawdown,
		Peak:      e.peakEquity,
		Trough:    e.portfolio.TotalValue,
	}
	
	e.drawdownCurve = append(e.drawdownCurve, point)
}

// advanceTime 前进时间
func (e *Engine) advanceTime() {
	// 前进到下一个市场数据点
	var nextTime *time.Time
	
	for _, data := range e.marketData {
		if data.Timestamp.After(e.currentTime) {
			if nextTime == nil || data.Timestamp.Before(*nextTime) {
				t := data.Timestamp
				nextTime = &t
			}
		}
	}
	
	if nextTime != nil {
		e.currentTime = *nextTime
	} else {
		// 没有更多数据，前进到结束时间
		e.currentTime = e.config.EndTime
	}
}

// shouldTakeSnapshot 是否应该记录快照
func (e *Engine) shouldTakeSnapshot() bool {
	// 每天记录一次快照
	if e.lastSnapshotTime.IsZero() {
		return true
	}
	
	return e.currentTime.Sub(e.lastSnapshotTime) >= 24*time.Hour
}

// takePortfolioSnapshot 记录投资组合快照
func (e *Engine) takePortfolioSnapshot() {
	snapshot := Portfolio{
		Timestamp:   e.currentTime,
		TotalValue:  e.portfolio.TotalValue,
		Cash:        e.portfolio.Cash,
		Positions:   make(map[string]Position),
		DailyPnL:    e.portfolio.TotalPnL - e.getPreviousTotalPnL(),
		TotalPnL:    e.portfolio.TotalPnL,
		TotalReturn: e.portfolio.TotalReturn,
	}
	
	// 复制持仓
	for marketID, trade := range e.activeTrades {
		if data := e.getLatestMarketData(marketID); data != nil {
			position := Position{
				MarketID:     marketID,
				Side:         trade.Signal,
				EntryTime:    trade.EntryTime,
				EntryPrice:   trade.EntryPrice,
				CurrentPrice: data.Price,
				Size:         trade.PositionSize,
				Value:        trade.PositionSize * data.Price,
				UnrealizedPnL: trade.PnL,
				StopLoss:     trade.StopLoss,
				TakeProfit:   trade.TakeProfit,
			}
			snapshot.Positions[marketID] = position
		}
	}
	
	e.portfolioSnapshots = append(e.portfolioSnapshots, snapshot)
	e.lastSnapshotTime = e.currentTime
}

// getPreviousTotalPnL 获取前一次的总盈亏
func (e *Engine) getPreviousTotalPnL() float64 {
	if len(e.portfolioSnapshots) == 0 {
		return 0
	}
	
	return e.portfolioSnapshots[len(e.portfolioSnapshots)-1].TotalPnL
}

// closeAllPositions 关闭所有仓位
func (e *Engine) closeAllPositions() {
	for _, trade := range e.activeTrades {
		if data := e.getLatestMarketData(trade.MarketID); data != nil {
			e.closeTrade(trade, data.Price, "end_of_backtest")
		}
	}
}

// calculateResult 计算结果
func (e *Engine) calculateResult() *BacktestResult {
	result := &BacktestResult{
		Config:        e.config,
		StartTime:     e.config.StartTime,
		EndTime:       e.config.EndTime,
		DurationDays:  e.config.EndTime.Sub(e.config.StartTime).Hours() / 24,
		FinalCapital:  e.portfolio.TotalValue,
		TotalPnL:      e.portfolio.TotalPnL,
		TotalReturn:   e.portfolio.TotalReturn,
		MaxDrawdown:   e.maxDrawdown,
		Trades:        e.closedTrades,
		PortfolioSnapshots: e.portfolioSnapshots,
		EquityCurve:   e.equityCurve,
		DrawdownCurve: e.drawdownCurve,
		Errors:        e.errors,
		Warnings:      e.warnings,
	}
	
	// 计算详细统计
	e.calculateDetailedStats(result)
	
	return result
}

// calculateDetailedStats 计算详细统计
func (e *Engine) calculateDetailedStats(result *BacktestResult) {
	// 交易统计
	result.TotalTrades = len(e.closedTrades)
	
	var totalWin, totalLoss float64
	var winningTrades, losingTrades int
	var holdingHoursSum float64
	var maxHoldingHours, minHoldingHours float64
	
	for i, trade := range e.closedTrades {
		if trade.PnL > 0 {
			winningTrades++
			totalWin += trade.PnL
		} else {
			losingTrades++
			totalLoss += math.Abs(trade.PnL)
		}
		
		// 计算持仓时间
		holdingHours := trade.ExitTime.Sub(trade.EntryTime).Hours()
		holdingHoursSum += holdingHours
		
		if i == 0 {
			maxHoldingHours = holdingHours
			minHoldingHours = holdingHours
		} else {
			if holdingHours > maxHoldingHours {
				maxHoldingHours = holdingHours
			}
			if holdingHours < minHoldingHours {
				minHoldingHours = holdingHours
			}
		}
		
		// 更新连续统计
		e.updateConsecutiveStats(result, trade.PnL > 0)
	}
	
	result.WinningTrades = winningTrades
	result.LosingTrades = losingTrades
	
	if result.TotalTrades > 0 {
		result.WinRate = float64(winningTrades) / float64(result.TotalTrades) * 100
		result.AvgHoldingHours = holdingHoursSum / float64(result.TotalTrades)
		result.MaxHoldingHours = maxHoldingHours
		result.MinHoldingHours = minHoldingHours
	}
	
	if winningTrades > 0 {
		result.AvgWin = totalWin / float64(winningTrades)
	}
	
	if losingTrades > 0 {
		result.AvgLoss = totalLoss / float64(losingTrades)
	}
	
	if result.TotalTrades > 0 {
		result.AvgTrade = e.portfolio.TotalPnL / float64(result.TotalTrades)
	}
	
	// 盈利因子
	if totalLoss > 0 {
		result.ProfitFactor = totalWin / totalLoss
	}
	
	// 年化收益率
	if result.DurationDays > 0 {
		years := result.DurationDays / 365
		if years > 0 {
			result.AnnualReturn = math.Pow(1+result.TotalReturn/100, 1/years) - 1
			result.AnnualReturn *= 100
		}
	}
	
	// 费用统计
	for _, trade := range e.closedTrades {
		result.TotalFees += trade.Fee
		result.TotalSlippage += trade.Slippage
	}
	
	// 市场统计
	result.MarketStats = make(map[string]MarketStat)
	for marketID, stats := range e.marketStats {
		result.MarketStats[marketID] = *stats
	}
	
	// 计算夏普比率和波动率
	e.calculateRiskMetrics(result)
}

// updateConsecutiveStats 更新连续统计
func (e *Engine) updateConsecutiveStats(result *BacktestResult, isWin bool) {
	if isWin {
		result.CurrentConsecutive = max(result.CurrentConsecutive+1, 0)
		if result.CurrentConsecutive > result.MaxConsecutiveWins {
			result.MaxConsecutiveWins = result.CurrentConsecutive
		}
	} else {
		result.CurrentConsecutive = min(result.CurrentConsecutive-1, 0)
		if -result.CurrentConsecutive > result.MaxConsecutiveLosses {
			result.MaxConsecutiveLosses = -result.CurrentConsecutive
		}
	}
}

// calculateRiskMetrics 计算风险指标
func (e *Engine) calculateRiskMetrics(result *BacktestResult) {
	if len(e.equityCurve) < 2 {
		return
	}
	
	// 计算日收益率
	var returns []float64
	var totalReturn float64
	
	for i := 1; i < len(e.equityCurve); i++ {
		dailyReturn := (e.equityCurve[i].Value - e.equityCurve[i-1].Value) / e.equityCurve[i-1].Value
		returns = append(returns, dailyReturn)
		totalReturn += dailyReturn
	}
	
	// 平均收益率
	avgReturn := totalReturn / float64(len(returns))
	
	// 计算波动率（年化）
	var variance float64
	for _, r := range returns {
		variance += math.Pow(r-avgReturn, 2)
	}
	variance /= float64(len(returns))
	
	// 年化波动率（假设252个交易日）
	result.Volatility = math.Sqrt(variance) * math.Sqrt(252) * 100
	
	// 夏普比率（假设无风险利率为0）
	if result.Volatility > 0 {
		result.SharpeRatio = (result.AnnualReturn / 100) / (result.Volatility / 100)
	}
	
	// 索提诺比率（只考虑下行波动）
	var downsideVariance float64
	for _, r := range returns {
		if r < 0 {
			downsideVariance += math.Pow(r, 2)
		}
	}
	downsideVariance /= float64(len(returns))
	downsideVolatility := math.Sqrt(downsideVariance) * math.Sqrt(252) * 100
	
	if downsideVolatility > 0 {
		result.SortinoRatio = (result.AnnualReturn / 100) / (downsideVolatility / 100)
	}
}

// logTradeExecution 记录交易执行
func (e *Engine) logTradeExecution(trade *Trade) {
	// 这里可以添加日志记录逻辑
	// 例如：写入文件或数据库
}

// logTradeClose 记录交易关闭
func (e *Engine) logTradeClose(trade *Trade) {
	// 这里可以添加日志记录逻辑
}

// GetResult 获取结果
func (e *Engine) GetResult() *BacktestResult {
	return e.calculateResult()
}

// GenerateReport 生成报告
func (e *Engine) GenerateReport() *PerformanceReport {
	result := e.calculateResult()
	
	report := &PerformanceReport{
		Summary: SummaryStats{
			InitialCapital: e.config.InitialCapital,
			FinalCapital:   result.FinalCapital,
			TotalReturn:    result.TotalReturn,
			AnnualReturn:   result.AnnualReturn,
			TotalTrades:    result.TotalTrades,
			WinRate:        result.WinRate,
			ProfitFactor:   result.ProfitFactor,
		},
		RiskMetrics: RiskMetrics{
			MaxDrawdown:  result.MaxDrawdown,
			SharpeRatio:  result.SharpeRatio,
			SortinoRatio: result.SortinoRatio,
			Volatility:   result.Volatility,
			CalmarRatio:  result.AnnualReturn / math.Max(result.MaxDrawdown, 0.01),
		},
		TradeAnalysis: TradeAnalysis{
			AvgWinAmount:   result.AvgWin,
			AvgLossAmount:  result.AvgLoss,
			AvgTradeAmount: result.AvgTrade,
			LargestWin:     e.findLargestWin(),
			LargestLoss:    e.findLargestLoss(),
			AvgHoldingTime: result.AvgHoldingHours,
		},
		Charts: ChartData{
			EquityCurve:   e.convertToChartPoints(e.equityCurve),
			DrawdownCurve: e.convertToChartPointsDrawdown(e.drawdownCurve),
		},
	}
	
	// 计算市场分析
	report.MarketAnalysis = e.calculateMarketAnalysis(result)
	
	// 计算月度回报
	report.Charts.MonthlyReturns = e.calculateMonthlyReturns(result)
	
	// 计算交易分布
	report.Charts.TradeDistribution = e.calculateTradeDistribution(result)
	
	return report
}

// findLargestWin 查找最大盈利
func (e *Engine) findLargestWin() float64 {
	var largest float64
	for _, trade := range e.closedTrades {
		if trade.PnL > largest {
			largest = trade.PnL
		}
	}
	return largest
}

// findLargestLoss 查找最大亏损
func (e *Engine) findLargestLoss() float64 {
	var largest float64
	for _, trade := range e.closedTrades {
		if trade.PnL < largest {
			largest = trade.PnL
		}
	}
	return largest
}

// convertToChartPoints 转换为图表点
func (e *Engine) convertToChartPoints(points []EquityPoint) []ChartPoint {
	chartPoints := make([]ChartPoint, len(points))
	for i, point := range points {
		chartPoints[i] = ChartPoint{
			X: point.Timestamp,
			Y: point.Value,
		}
	}
	return chartPoints
}

// convertToChartPointsDrawdown 转换为回撤图表点
func (e *Engine) convertToChartPointsDrawdown(points []DrawdownPoint) []ChartPoint {
	chartPoints := make([]ChartPoint, len(points))
	for i, point := range points {
		chartPoints[i] = ChartPoint{
			X: point.Timestamp,
			Y: point.Drawdown,
		}
	}
	return chartPoints
}

// calculateMarketAnalysis 计算市场分析
func (e *Engine) calculateMarketAnalysis(result *BacktestResult) MarketAnalysis {
	analysis := MarketAnalysis{
		TopMarkets:   make([]MarketPerformance, 0),
		WorstMarkets: make([]MarketPerformance, 0),
		MarketCorrelation: make(map[string]float64),
	}
	
	// 收集市场表现
	var performances []MarketPerformance
	for marketID, stats := range result.MarketStats {
		performance := MarketPerformance{
			MarketID: marketID,
			Trades:   stats.TotalTrades,
			WinRate:  stats.WinRate,
			TotalPnL: stats.TotalPnL,
			AvgPnL:   stats.AvgReturn,
		}
		performances = append(performances, performance)
	}
	
	// 按总盈亏排序
	sort.Slice(performances, func(i, j int) bool {
		return performances[i].TotalPnL > performances[j].TotalPnL
	})
	
	// 取前5名和后5名
	topCount := min(5, len(performances))
	analysis.TopMarkets = performances[:topCount]
	
	if len(performances) > topCount {
		analysis.WorstMarkets = performances[len(performances)-topCount:]
		// 反转顺序，从最差到较好
		for i, j := 0, len(analysis.WorstMarkets)-1; i < j; i, j = i+1, j-1 {
			analysis.WorstMarkets[i], analysis.WorstMarkets[j] = 
				analysis.WorstMarkets[j], analysis.WorstMarkets[i]
		}
	}
	
	return analysis
}

// calculateMonthlyReturns 计算月度回报
func (e *Engine) calculateMonthlyReturns(result *BacktestResult) []MonthlyReturn {
	monthlyReturns := make(map[string]*MonthlyReturn)
	
	// 按月份分组交易
	for _, trade := range result.Trades {
		monthKey := trade.ExitTime.Format("2006-01")
		
		mr, exists := monthlyReturns[monthKey]
		if !exists {
			mr = &MonthlyReturn{
				Month: trade.ExitTime.Format("January 2006"),
			}
			monthlyReturns[monthKey] = mr
		}
		
		mr.PnL += trade.PnL
		mr.Trades++
	}
	
	// 计算月度回报率
	for monthKey, mr := range monthlyReturns {
		// 查找该月的起始和结束权益
		startEquity, endEquity := e.getMonthlyEquity(monthKey, result)
		
		if startEquity > 0 {
			mr.Return = (endEquity - startEquity) / startEquity * 100
		}
	}
	
	// 转换为切片并排序
	var returns []MonthlyReturn
	for _, mr := range monthlyReturns {
		returns = append(returns, *mr)
	}
	
	sort.Slice(returns, func(i, j int) bool {
		return returns[i].Month < returns[j].Month
	})
	
	return returns
}

// getMonthlyEquity 获取月度起始和结束权益
func (e *Engine) getMonthlyEquity(monthKey string, result *BacktestResult) (float64, float64) {
	var startEquity, endEquity float64
	yearMonth := monthKey + "-01"
	monthStart, _ := time.Parse("2006-01-02", yearMonth)
	monthEnd := monthStart.AddDate(0, 1, -1)
	
	// 查找该月的第一个和最后一个权益点
	for _, point := range result.EquityCurve {
		pointMonth := point.Timestamp.Format("2006-01")
		
		if pointMonth == monthKey {
			if startEquity == 0 || point.Timestamp.Before(monthStart.Add(24*time.Hour)) {
				startEquity = point.Value
			}
			if point.Timestamp.Before(monthEnd) {
				endEquity = point.Value
			}
		}
	}
	
	return startEquity, endEquity
}

// calculateTradeDistribution 计算交易分布
func (e *Engine) calculateTradeDistribution(result *BacktestResult) []TradeDistribution {
	// 定义盈亏区间
	ranges := []struct {
		name   string
		min    float64
		max    float64
	}{
		{"<-20%", -math.MaxFloat64, -20},
		{"-20% to -10%", -20, -10},
		{"-10% to -5%", -10, -5},
		{"-5% to 0%", -5, 0},
		{"0% to 5%", 0, 5},
		{"5% to 10%", 5, 10},
		{"10% to 20%", 10, 20},
		{">20%", 20, math.MaxFloat64},
	}
	
	distribution := make([]TradeDistribution, len(ranges))
	
	// 统计每个区间的交易数量
	for i, r := range ranges {
		distribution[i] = TradeDistribution{
			Range: r.name,
			Count: 0,
		}
		
		for _, trade := range result.Trades {
			if trade.PnLPercent >= r.min && trade.PnLPercent < r.max {
				distribution[i].Count++
			}
		}
	}
	
	// 计算百分比
	totalTrades := len(result.Trades)
	if totalTrades > 0 {
		for i := range distribution {
			distribution[i].Percent = float64(distribution[i].Count) / float64(totalTrades) * 100
		}
	}
	
	return distribution
}

// ExportCSV 导出CSV
func (e *Engine) ExportCSV(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	
	writer := csv.NewWriter(file)
	defer writer.Flush()
	
	// 写入交易记录
	headers := []string{
		"TradeID", "MarketID", "Signal", "EntryTime", "EntryPrice",
		"ExitTime", "ExitPrice", "PositionSize", "PnL", "PnLPercent",
		"Fee", "Slippage", "Status", "ExitReason",
	}
	
	if err := writer.Write(headers); err != nil {
		return err
	}
	
	for _, trade := range e.closedTrades {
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

// ExportJSON 导出JSON
func (e *Engine) ExportJSON(path string) error {
	result := e.calculateResult()
	
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(path, data, 0644)
}

// 辅助函数
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// 实现BacktestEngine接口
var _ BacktestEngine = (*Engine)(nil)
