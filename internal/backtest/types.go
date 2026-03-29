package backtest

import (
	"time"
)

// BacktestConfig 回测配置
type BacktestConfig struct {
	// 回测时间范围
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	
	// 初始资金
	InitialCapital float64 `json:"initial_capital"`
	
	// 交易费用
	TransactionFee float64 `json:"transaction_fee"` // 百分比，例如0.001表示0.1%
	
	// 滑点设置
	Slippage float64 `json:"slippage"` // 百分比
	
	// 仓位管理
	PositionSizing struct {
		FixedAmount   float64 `json:"fixed_amount"`   // 固定金额
		Percentage    float64 `json:"percentage"`     // 资金百分比
		MaxPosition   float64 `json:"max_position"`   // 最大仓位
		MinPosition   float64 `json:"min_position"`   // 最小仓位
	} `json:"position_sizing"`
	
	// 风险控制
	RiskManagement struct {
		StopLoss      float64 `json:"stop_loss"`      // 止损百分比
		TakeProfit    float64 `json:"take_profit"`    // 止盈百分比
		TrailingStop  float64 `json:"trailing_stop"`  // 移动止损百分比
		MaxDrawdown   float64 `json:"max_drawdown"`   // 最大回撤限制
		MaxConsecutiveLosses int `json:"max_consecutive_losses"` // 最大连续亏损
	} `json:"risk_management"`
	
	// 策略参数
	Strategy struct {
		MinConfidence   float64 `json:"min_confidence"`   // 最小置信度
		MinRiskReward   float64 `json:"min_risk_reward"`  // 最小风险回报比
		MaxHoldingHours int     `json:"max_holding_hours"` // 最大持仓时间
	} `json:"strategy"`
}

// MarketData 市场数据
type MarketData struct {
	Timestamp   time.Time `json:"timestamp"`
	MarketID    string    `json:"market_id"`
	MarketTitle string    `json:"market_title"`
	Price       float64   `json:"price"`
	Volume      float64   `json:"volume"`
	High        float64   `json:"high,omitempty"`
	Low         float64   `json:"low,omitempty"`
	Open        float64   `json:"open,omitempty"`
	Close       float64   `json:"close,omitempty"`
}

// TradingSignal 交易信号
type TradingSignal struct {
	Timestamp    time.Time `json:"timestamp"`
	MarketID     string    `json:"market_id"`
	Signal       string    `json:"signal"` // "BUY", "SELL", "HOLD"
	Confidence   float64   `json:"confidence"`
	EntryPrice   float64   `json:"entry_price"`
	TargetPrice  float64   `json:"target_price"`
	StopLoss     float64   `json:"stop_loss"`
	PositionSize float64   `json:"position_size"`
	RiskReward   float64   `json:"risk_reward"`
	Rationale    string    `json:"rationale"`
	Source       string    `json:"source"` // "agent", "manual", "strategy"
}

// Trade 交易记录
type Trade struct {
	TradeID      string    `json:"trade_id"`
	MarketID     string    `json:"market_id"`
	Signal       string    `json:"signal"`
	EntryTime    time.Time `json:"entry_time"`
	EntryPrice   float64   `json:"entry_price"`
	ExitTime     time.Time `json:"exit_time,omitempty"`
	ExitPrice    float64   `json:"exit_price,omitempty"`
	PositionSize float64   `json:"position_size"`
	StopLoss     float64   `json:"stop_loss"`
	TakeProfit   float64   `json:"take_profit"`
	Fee          float64   `json:"fee"`
	Slippage     float64   `json:"slippage"`
	PnL          float64   `json:"pnl"`
	PnLPercent   float64   `json:"pnl_percent"`
	Status       string    `json:"status"` // "open", "closed", "stopped", "cancelled"
	ExitReason   string    `json:"exit_reason,omitempty"` // "target", "stop_loss", "timeout", "manual"
}

// Portfolio 投资组合状态
type Portfolio struct {
	Timestamp    time.Time         `json:"timestamp"`
	TotalValue   float64           `json:"total_value"`
	Cash         float64           `json:"cash"`
	Positions    map[string]Position `json:"positions"`
	DailyPnL     float64           `json:"daily_pnl"`
	TotalPnL     float64           `json:"total_pnl"`
	TotalReturn  float64           `json:"total_return"` // 百分比
}

// Position 仓位信息
type Position struct {
	MarketID     string    `json:"market_id"`
	Side         string    `json:"side"` // "long", "short"
	EntryTime    time.Time `json:"entry_time"`
	EntryPrice   float64   `json:"entry_price"`
	CurrentPrice float64   `json:"current_price"`
	Size         float64   `json:"size"`
	Value        float64   `json:"value"`
	UnrealizedPnL float64  `json:"unrealized_pnl"`
	StopLoss     float64   `json:"stop_loss"`
	TakeProfit   float64   `json:"take_profit"`
}

// BacktestResult 回测结果
type BacktestResult struct {
	// 基本信息
	Config        BacktestConfig `json:"config"`
	StartTime     time.Time      `json:"start_time"`
	EndTime       time.Time      `json:"end_time"`
	DurationDays  float64        `json:"duration_days"`
	
	// 绩效指标
	TotalReturn   float64 `json:"total_return"`   // 总收益率
	AnnualReturn  float64 `json:"annual_return"`  // 年化收益率
	TotalPnL      float64 `json:"total_pnl"`      // 总盈亏金额
	FinalCapital  float64 `json:"final_capital"`  // 最终资金
	
	// 风险指标
	MaxDrawdown   float64 `json:"max_drawdown"`   // 最大回撤
	SharpeRatio   float64 `json:"sharpe_ratio"`   // 夏普比率
	SortinoRatio  float64 `json:"sortino_ratio"`  // 索提诺比率
	Volatility    float64 `json:"volatility"`     // 波动率
	WinRate       float64 `json:"win_rate"`       // 胜率
	
	// 交易统计
	TotalTrades   int     `json:"total_trades"`
	WinningTrades int     `json:"winning_trades"`
	LosingTrades  int     `json:"losing_trades"`
	AvgWin        float64 `json:"avg_win"`        // 平均盈利
	AvgLoss       float64 `json:"avg_loss"`       // 平均亏损
	AvgTrade      float64 `json:"avg_trade"`      // 平均交易盈亏
	ProfitFactor  float64 `json:"profit_factor"`  // 盈利因子
	
	// 连续统计
	MaxConsecutiveWins   int `json:"max_consecutive_wins"`
	MaxConsecutiveLosses int `json:"max_consecutive_losses"`
	CurrentConsecutive   int `json:"current_consecutive"`
	
	// 时间统计
	AvgHoldingHours float64 `json:"avg_holding_hours"`
	MaxHoldingHours float64 `json:"max_holding_hours"`
	MinHoldingHours float64 `json:"min_holding_hours"`
	
	// 费用统计
	TotalFees     float64 `json:"total_fees"`
	TotalSlippage float64 `json:"total_slippage"`
	
	// 详细数据
	Trades        []Trade      `json:"trades"`
	PortfolioSnapshots []Portfolio `json:"portfolio_snapshots"`
	EquityCurve   []EquityPoint `json:"equity_curve"`
	DrawdownCurve []DrawdownPoint `json:"drawdown_curve"`
	
	// 按市场统计
	MarketStats  map[string]MarketStat `json:"market_stats"`
	
	// 错误和警告
	Errors       []string `json:"errors,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
}

// EquityPoint 权益曲线点
type EquityPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// DrawdownPoint 回撤曲线点
type DrawdownPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Drawdown  float64   `json:"drawdown"` // 百分比
	Peak      float64   `json:"peak"`
	Trough    float64   `json:"trough"`
}

// MarketStat 市场统计
type MarketStat struct {
	MarketID      string  `json:"market_id"`
	TotalTrades   int     `json:"total_trades"`
	WinningTrades int     `json:"winning_trades"`
	TotalPnL      float64 `json:"total_pnl"`
	WinRate       float64 `json:"win_rate"`
	AvgReturn     float64 `json:"avg_return"`
	BestTrade     float64 `json:"best_trade"`
	WorstTrade    float64 `json:"worst_trade"`
}

// PerformanceReport 性能报告
type PerformanceReport struct {
	Summary      SummaryStats   `json:"summary"`
	RiskMetrics  RiskMetrics    `json:"risk_metrics"`
	TradeAnalysis TradeAnalysis `json:"trade_analysis"`
	MarketAnalysis MarketAnalysis `json:"market_analysis"`
	Charts       ChartData      `json:"charts"`
}

// SummaryStats 汇总统计
type SummaryStats struct {
	InitialCapital float64 `json:"initial_capital"`
	FinalCapital   float64 `json:"final_capital"`
	TotalReturn    float64 `json:"total_return"`
	AnnualReturn   float64 `json:"annual_return"`
	TotalTrades    int     `json:"total_trades"`
	WinRate        float64 `json:"win_rate"`
	ProfitFactor   float64 `json:"profit_factor"`
}

// RiskMetrics 风险指标
type RiskMetrics struct {
	MaxDrawdown    float64 `json:"max_drawdown"`
	SharpeRatio    float64 `json:"sharpe_ratio"`
	SortinoRatio   float64 `json:"sortino_ratio"`
	Volatility     float64 `json:"volatility"`
	CalmarRatio    float64 `json:"calmar_ratio"`
	ValueAtRisk    float64 `json:"value_at_risk"`
	ExpectedShortfall float64 `json:"expected_shortfall"`
}

// TradeAnalysis 交易分析
type TradeAnalysis struct {
	AvgWinAmount   float64 `json:"avg_win_amount"`
	AvgLossAmount  float64 `json:"avg_loss_amount"`
	AvgTradeAmount float64 `json:"avg_trade_amount"`
	LargestWin     float64 `json:"largest_win"`
	LargestLoss    float64 `json:"largest_loss"`
	AvgHoldingTime float64 `json:"avg_holding_time"`
	ProfitDays     int     `json:"profit_days"`
	LossDays       int     `json:"loss_days"`
}

// MarketAnalysis 市场分析
type MarketAnalysis struct {
	TopMarkets    []MarketPerformance `json:"top_markets"`
	WorstMarkets  []MarketPerformance `json:"worst_markets"`
	MarketCorrelation map[string]float64 `json:"market_correlation"`
}

// MarketPerformance 市场表现
type MarketPerformance struct {
	MarketID string  `json:"market_id"`
	Trades   int     `json:"trades"`
	WinRate  float64 `json:"win_rate"`
	TotalPnL float64 `json:"total_pnl"`
	AvgPnL   float64 `json:"avg_pnl"`
}

// ChartData 图表数据
type ChartData struct {
	EquityCurve   []ChartPoint `json:"equity_curve"`
	DrawdownCurve []ChartPoint `json:"drawdown_curve"`
	MonthlyReturns []MonthlyReturn `json:"monthly_returns"`
	TradeDistribution []TradeDistribution `json:"trade_distribution"`
}

// ChartPoint 图表点
type ChartPoint struct {
	X time.Time `json:"x"`
	Y float64   `json:"y"`
}

// MonthlyReturn 月度回报
type MonthlyReturn struct {
	Month  string  `json:"month"`
	Return float64 `json:"return"`
	PnL    float64 `json:"pnl"`
	Trades int     `json:"trades"`
}

// TradeDistribution 交易分布
type TradeDistribution struct {
	Range   string  `json:"range"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

// BacktestEngine 回测引擎接口
type BacktestEngine interface {
	// 运行回测
	Run() (*BacktestResult, error)
	
	// 添加市场数据
	AddMarketData(data []MarketData) error
	
	// 添加交易信号
	AddTradingSignals(signals []TradingSignal) error
	
	// 获取结果
	GetResult() *BacktestResult
	
	// 生成报告
	GenerateReport() *PerformanceReport
	
	// 导出数据
	ExportCSV(path string) error
	ExportJSON(path string) error
}