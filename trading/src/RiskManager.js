const winston = require('winston');
const Redis = require('redis');

// 配置日志
const logger = winston.createLogger({
  level: 'info',
  format: winston.format.combine(
    winston.format.timestamp(),
    winston.format.json()
  ),
  transports: [
    new winston.transports.File({ filename: 'logs/risk.log', level: 'error' }),
    new winston.transports.File({ filename: 'logs/combined.log' })
  ]
});

class RiskManager {
  constructor(config = {}) {
    this.config = {
      // 最大仓位限制
      maxPositionPerMarket: config.maxPositionPerMarket || 10000, // USDC
      maxTotalExposure: config.maxTotalExposure || 50000, // USDC
      
      // 止损设置
      stopLossPercentage: config.stopLossPercentage || 0.10, // 10%
      trailingStopPercentage: config.trailingStopPercentage || 0.05, // 5%
      
      // 风险限制
      maxDailyLoss: config.maxDailyLoss || 0.20, // 20% of capital
      maxConsecutiveLosses: config.maxConsecutiveLosses || 5,
      
      // 交易频率限制
      maxOrdersPerMinute: config.maxOrdersPerMinute || 10,
      maxOrdersPerHour: config.maxOrdersPerHour || 50,
      
      // 最小利润要求
      minProfitMargin: config.minProfitMargin || 0.02, // 2%
      minRiskRewardRatio: config.minRiskRewardRatio || 1.5,
      
      // Redis配置
      redisUrl: config.redisUrl || 'redis://localhost:6379',
      ...config
    };

    // 初始化Redis客户端
    this.redisClient = Redis.createClient({ url: this.config.redisUrl });
    this.redisClient.connect().catch(err => {
      logger.error('Failed to connect to Redis', { error: err.message });
    });

    // 交易统计
    this.tradeStats = {
      dailyPnL: 0,
      totalTrades: 0,
      winningTrades: 0,
      losingTrades: 0,
      consecutiveLosses: 0,
      ordersToday: 0,
      lastReset: new Date().toISOString().split('T')[0]
    };

    logger.info('RiskManager initialized', { config: this.config });
  }

  /**
   * 检查交易是否允许执行
   */
  async checkTradeAllowed(tradeData) {
    const checks = [
      this._checkPositionLimits(tradeData),
      this._checkDailyLossLimit(),
      this._checkConsecutiveLosses(),
      this._checkOrderFrequency(),
      this._checkProfitMargin(tradeData),
      this._checkMarketConditions(tradeData)
    ];

    const results = await Promise.all(checks);
    const failedChecks = results.filter(result => !result.allowed);

    if (failedChecks.length > 0) {
      return {
        allowed: false,
        reasons: failedChecks.map(check => check.reason),
        details: failedChecks
      };
    }

    return { allowed: true };
  }

  /**
   * 检查仓位限制
   */
  async _checkPositionLimits(tradeData) {
    try {
      const { marketId, amount, price, side } = tradeData;
      
      // 计算新仓位的价值
      const positionValue = amount * price;
      
      // 检查单个市场仓位限制
      const marketPositionKey = `position:${marketId}:${this.wallet?.address || 'default'}`;
      const currentMarketPosition = await this.redisClient.get(marketPositionKey) || 0;
      const newMarketPosition = parseFloat(currentMarketPosition) + 
        (side === 'buy' ? positionValue : -positionValue);

      if (Math.abs(newMarketPosition) > this.config.maxPositionPerMarket) {
        return {
          allowed: false,
          reason: `Market position limit exceeded: ${Math.abs(newMarketPosition)} > ${this.config.maxPositionPerMarket}`,
          check: 'position_limits'
        };
      }

      // 检查总风险暴露
      const totalExposureKey = `exposure:total:${this.wallet?.address || 'default'}`;
      const currentTotalExposure = await this.redisClient.get(totalExposureKey) || 0;
      const newTotalExposure = parseFloat(currentTotalExposure) + positionValue;

      if (newTotalExposure > this.config.maxTotalExposure) {
        return {
          allowed: false,
          reason: `Total exposure limit exceeded: ${newTotalExposure} > ${this.config.maxTotalExposure}`,
          check: 'total_exposure'
        };
      }

      return { allowed: true, check: 'position_limits' };
    } catch (error) {
      logger.error('Error checking position limits', { error: error.message });
      return { allowed: false, reason: 'Error checking position limits', check: 'position_limits' };
    }
  }

  /**
   * 检查每日亏损限制
   */
  async _checkDailyLossLimit() {
    try {
      // 检查是否需要重置每日统计
      await this._resetDailyStatsIfNeeded();

      const dailyLossKey = `stats:daily_pnl:${this.wallet?.address || 'default'}`;
      const dailyPnL = await this.redisClient.get(dailyLossKey) || 0;
      
      const maxDailyLossAmount = this.config.maxDailyLoss * this.config.initialCapital;

      if (parseFloat(dailyPnL) < -maxDailyLossAmount) {
        return {
          allowed: false,
          reason: `Daily loss limit exceeded: ${dailyPnL} < -${maxDailyLossAmount}`,
          check: 'daily_loss_limit'
        };
      }

      return { allowed: true, check: 'daily_loss_limit' };
    } catch (error) {
      logger.error('Error checking daily loss limit', { error: error.message });
      return { allowed: false, reason: 'Error checking daily loss limit', check: 'daily_loss_limit' };
    }
  }

  /**
   * 检查连续亏损
   */
  async _checkConsecutiveLosses() {
    try {
      const consecutiveLossesKey = `stats:consecutive_losses:${this.wallet?.address || 'default'}`;
      const consecutiveLosses = await this.redisClient.get(consecutiveLossesKey) || 0;

      if (parseInt(consecutiveLosses) >= this.config.maxConsecutiveLosses) {
        return {
          allowed: false,
          reason: `Max consecutive losses reached: ${consecutiveLosses}`,
          check: 'consecutive_losses'
        };
      }

      return { allowed: true, check: 'consecutive_losses' };
    } catch (error) {
      logger.error('Error checking consecutive losses', { error: error.message });
      return { allowed: false, reason: 'Error checking consecutive losses', check: 'consecutive_losses' };
    }
  }

  /**
   * 检查订单频率
   */
  async _checkOrderFrequency() {
    try {
      const now = Date.now();
      const minuteKey = `orders:minute:${Math.floor(now / 60000)}:${this.wallet?.address || 'default'}`;
      const hourKey = `orders:hour:${Math.floor(now / 3600000)}:${this.wallet?.address || 'default'}`;

      const minuteCount = await this.redisClient.get(minuteKey) || 0;
      const hourCount = await this.redisClient.get(hourKey) || 0;

      if (parseInt(minuteCount) >= this.config.maxOrdersPerMinute) {
        return {
          allowed: false,
          reason: `Orders per minute limit exceeded: ${minuteCount}`,
          check: 'order_frequency'
        };
      }

      if (parseInt(hourCount) >= this.config.maxOrdersPerHour) {
        return {
          allowed: false,
          reason: `Orders per hour limit exceeded: ${hourCount}`,
          check: 'order_frequency'
        };
      }

      return { allowed: true, check: 'order_frequency' };
    } catch (error) {
      logger.error('Error checking order frequency', { error: error.message });
      return { allowed: false, reason: 'Error checking order frequency', check: 'order_frequency' };
    }
  }

  /**
   * 检查利润空间
   */
  async _checkProfitMargin(tradeData) {
    const { price, targetPrice, stopLoss } = tradeData;

    if (!targetPrice || !stopLoss) {
      return { allowed: true, check: 'profit_margin' }; // 如果没有设置目标价和止损，跳过检查
    }

    // 计算风险回报比
    const risk = Math.abs(price - stopLoss);
    const reward = Math.abs(targetPrice - price);
    const riskRewardRatio = reward / risk;

    // 计算利润空间
    const profitMargin = (targetPrice - price) / price;

    if (riskRewardRatio < this.config.minRiskRewardRatio) {
      return {
        allowed: false,
        reason: `Risk-reward ratio too low: ${riskRewardRatio.toFixed(2)} < ${this.config.minRiskRewardRatio}`,
        check: 'profit_margin'
      };
    }

    if (profitMargin < this.config.minProfitMargin) {
      return {
        allowed: false,
        reason: `Profit margin too low: ${profitMargin.toFixed(4)} < ${this.config.minProfitMargin}`,
        check: 'profit_margin'
      };
    }

    return { allowed: true, check: 'profit_margin' };
  }

  /**
   * 检查市场条件
   */
  async _checkMarketConditions(tradeData) {
    const { marketId, price } = tradeData;

    try {
      // 检查价格异常（例如：价格波动过大）
      const priceHistoryKey = `price:history:${marketId}`;
      const priceHistory = await this.redisClient.lRange(priceHistoryKey, 0, 9); // 最近10个价格

      if (priceHistory.length >= 5) {
        const recentPrices = priceHistory.map(p => parseFloat(p));
        const avgPrice = recentPrices.reduce((a, b) => a + b, 0) / recentPrices.length;
        const priceDeviation = Math.abs(price - avgPrice) / avgPrice;

        // 如果价格偏离平均值超过20%，可能是异常
        if (priceDeviation > 0.20) {
          return {
            allowed: false,
            reason: `Price deviation too high: ${priceDeviation.toFixed(4)}`,
            check: 'market_conditions'
          };
        }
      }

      // 检查交易量（需要实际市场数据）
      // 这里可以添加更多市场条件检查

      return { allowed: true, check: 'market_conditions' };
    } catch (error) {
      logger.error('Error checking market conditions', { error: error.message });
      return { allowed: true, check: 'market_conditions' }; // 出错时允许交易
    }
  }

  /**
   * 记录交易结果
   */
  async recordTradeResult(tradeResult) {
    try {
      const { marketId, side, amount, entryPrice, exitPrice, pnl, timestamp } = tradeResult;

      // 更新每日PnL
      const dailyPnLKey = `stats:daily_pnl:${this.wallet?.address || 'default'}`;
      await this.redisClient.incrByFloat(dailyPnLKey, pnl);

      // 更新连续亏损统计
      const consecutiveLossesKey = `stats:consecutive_losses:${this.wallet?.address || 'default'}`;
      if (pnl < 0) {
        await this.redisClient.incr(consecutiveLossesKey);
      } else {
        await this.redisClient.set(consecutiveLossesKey, 0);
      }

      // 更新总交易统计
      const totalTradesKey = `stats:total_trades:${this.wallet?.address || 'default'}`;
      await this.redisClient.incr(totalTradesKey);

      if (pnl > 0) {
        const winningTradesKey = `stats:winning_trades:${this.wallet?.address || 'default'}`;
        await this.redisClient.incr(winningTradesKey);
      } else {
        const losingTradesKey = `stats:losing_trades:${this.wallet?.address || 'default'}`;
        await this.redisClient.incr(losingTradesKey);
      }

      // 更新仓位
      const positionValue = amount * entryPrice;
      const marketPositionKey = `position:${marketId}:${this.wallet?.address || 'default'}`;
      const positionChange = side === 'buy' ? positionValue : -positionValue;
      await this.redisClient.incrByFloat(marketPositionKey, positionChange);

      // 记录交易历史
      const tradeHistoryKey = `history:trades:${this.wallet?.address || 'default'}`;
      const tradeRecord = {
        marketId,
        side,
        amount,
        entryPrice,
        exitPrice,
        pnl,
        timestamp: timestamp || new Date().toISOString()
      };
      
      await this.redisClient.lPush(tradeHistoryKey, JSON.stringify(tradeRecord));
      await this.redisClient.lTrim(tradeHistoryKey, 0, 999); // 保留最近1000条记录

      logger.info('Trade result recorded', tradeRecord);

    } catch (error) {
      logger.error('Error recording trade result', { error: error.message });
    }
  }

  /**
   * 记录订单执行
   */
  async recordOrderExecution() {
    try {
      const now = Date.now();
      const minuteKey = `orders:minute:${Math.floor(now / 60000)}:${this.wallet?.address || 'default'}`;
      const hourKey = `orders:hour:${Math.floor(now / 3600000)}:${this.wallet?.address || 'default'}`;

      await this.redisClient.incr(minuteKey);
      await this.redisClient.incr(hourKey);

      // 设置过期时间
      await this.redisClient.expire(minuteKey, 120); // 2分钟过期
      await this.redisClient.expire(hourKey, 7200); // 2小时过期

    } catch (error) {
      logger.error('Error recording order execution', { error: error.message });
    }
  }

  /**
   * 重置每日统计（如果需要）
   */
  async _resetDailyStatsIfNeeded() {
    try {
      const today = new Date().toISOString().split('T')[0];
      const lastResetKey = `stats:last_reset:${this.wallet?.address || 'default'}`;
      const lastReset = await this.redisClient.get(lastResetKey);

      if (lastReset !== today) {
        // 重置每日统计
        const dailyPnLKey = `stats:daily_pnl:${this.wallet?.address || 'default'}`;
        await this.redisClient.set(dailyPnLKey, 0);
        await this.redisClient.set(lastResetKey, today);
        
        logger.info('Daily stats reset', { date: today });
      }
    } catch (error) {
      logger.error('Error resetting daily stats', { error: error.message });
    }
  }

  /**
   * 获取风险报告
   */
  async getRiskReport() {
    try {
      const keys = [
        `stats:daily_pnl:${this.wallet?.address || 'default'}`,
        `stats:total_trades:${this.wallet?.address || 'default'}`,
        `stats:winning_trades:${this.wallet?.address || 'default'}`,
        `stats:losing_trades:${this.wallet?.address || 'default'}`,
        `stats:consecutive_losses:${this.wallet?.address || 'default'}`
      ];

      const values = await this.redisClient.mGet(keys);

      const report = {
        dailyPnL: parseFloat(values[0] || 0),
        totalTrades: parseInt(values[1] || 0),
        winningTrades: parseInt(values[2] || 0),
        losingTrades: parseInt(values[3] || 0),
        winRate: values[1] > 0 ? (parseInt(values[2] || 0) / parseInt(values[1])) * 100 : 0,
        consecutiveLosses: parseInt(values[4] || 0),
        timestamp: new Date().toISOString()
      };

      return report;
    } catch (error) {
      logger.error('Error getting risk report', { error: error.message });
      return null;
    }
  }

  /**
   * 设置钱包地址（用于多账户管理）
   */
  setWalletAddress(address) {
    this.wallet = { address };
  }

  /**
   * 设置初始资本
   */
  setInitialCapital(capital) {
    this.config.initialCapital = capital;
  }

  /**
   * 安全关闭
   */
  async shutdown() {
    try {
      await this.redisClient.quit();
      logger.info('RiskManager shutdown complete');
    } catch (error) {
      logger.error('Error during shutdown', { error: error.message });
    }
  }
}

module.exports = RiskManager;