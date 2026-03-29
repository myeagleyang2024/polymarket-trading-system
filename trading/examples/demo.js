#!/usr/bin/env node

/**
 * Polymarket交易系统演示脚本
 * 展示如何使用交易引擎进行自动交易
 */

require('dotenv').config();
const TradingEngine = require('../src/TradingEngine');
const winston = require('winston');

// 配置日志
const logger = winston.createLogger({
  level: 'info',
  format: winston.format.combine(
    winston.format.colorize(),
    winston.format.simple()
  ),
  transports: [new winston.transports.Console()]
});

// 演示配置
const demoConfig = {
  polymarket: {
    rpcUrl: process.env.RPC_URL || 'https://polygon-rpc.com',
    polymarketApiUrl: process.env.POLYMARKET_API_URL || 'https://gamma-api.polymarket.com',
    chainId: parseInt(process.env.CHAIN_ID) || 137,
    privateKey: process.env.PRIVATE_KEY || 'env:PRIVATE_KEY'
  },
  risk: {
    maxPositionPerMarket: 5000, // 测试用较小限制
    maxTotalExposure: 20000,
    stopLossPercentage: 0.05,   // 5%止损
    maxDailyLoss: 0.10,         // 10%最大日亏损
    maxConsecutiveLosses: 3,
    maxOrdersPerMinute: 5,
    minProfitMargin: 0.01,      // 1%最小利润
    minRiskRewardRatio: 1.2,
    redisUrl: 'redis://localhost:6379',
    initialCapital: 5000
  },
  trading: {
    defaultOrderType: 'limit',
    minConfidence: 0.6,
    minRiskReward: 1.2,
    monitorInterval: 3000
  }
};

// 演示交易信号
const demoSignals = [
  {
    market_id: 'clnb0ol2q0000l308kz8p1q2k',
    timestamp: new Date().toISOString(),
    trading_signal: {
      signal: 'BUY',
      confidence: 0.85,
      entry_price: 0.65,
      target_price: 0.72,
      stop_loss: 0.61,
      position_size: 100,
      risk_reward_ratio: 2.33,
      timeframe: 'SHORT_TERM',
      rationale: 'Strong bullish signal from AI analysis',
      key_factors: [
        'Positive news sentiment',
        'Increasing trading volume',
        'Technical breakout pattern'
      ],
      execution_priority: 'HIGH'
    }
  },
  {
    market_id: 'clnb0ol2q0000l308kz8p1q2k',
    timestamp: new Date().toISOString(),
    trading_signal: {
      signal: 'SELL',
      confidence: 0.75,
      entry_price: 0.70,
      target_price: 0.65,
      stop_loss: 0.73,
      position_size: 50,
      risk_reward_ratio: 1.67,
      timeframe: 'MEDIUM_TERM',
      rationale: 'Overbought conditions detected',
      key_factors: [
        'RSI above 70',
        'Resistance level reached',
        'Profit taking expected'
      ],
      execution_priority: 'MEDIUM'
    }
  }
];

async function runDemo() {
  logger.info('🚀 Starting Polymarket Trading System Demo');
  logger.info('===========================================');

  try {
    // 1. 初始化交易引擎
    logger.info('1. Initializing Trading Engine...');
    const engine = new TradingEngine(demoConfig);
    
    // 2. 启动引擎
    logger.info('2. Starting Trading Engine...');
    await engine.start();
    
    // 等待引擎完全启动
    await new Promise(resolve => setTimeout(resolve, 2000));
    
    // 3. 检查引擎状态
    logger.info('3. Checking Engine Status...');
    const status = engine.getStatus();
    logger.info(`   Status: ${status.isRunning ? 'RUNNING' : 'STOPPED'}`);
    logger.info(`   Healthy: ${status.isHealthy ? 'YES' : 'NO'}`);
    logger.info(`   Wallet: ${status.walletAddress}`);
    
    if (!status.isHealthy) {
      throw new Error('Engine is not healthy');
    }
    
    // 4. 获取余额
    logger.info('4. Checking Account Balance...');
    // 注意：实际余额检查在PolymarketClient内部进行
    
    // 5. 发送演示交易信号
    logger.info('5. Sending Demo Trading Signals...');
    
    for (let i = 0; i < demoSignals.length; i++) {
      const signal = demoSignals[i];
      logger.info(`   Signal ${i + 1}: ${signal.trading_signal.signal} ${signal.market_id}`);
      
      const result = await engine.receiveSignal(signal);
      
      if (result.success) {
        logger.info(`   ✓ Signal queued: ${result.signalId}`);
      } else {
        logger.error(`   ✗ Signal rejected: ${result.error}`);
      }
      
      // 等待信号处理
      await new Promise(resolve => setTimeout(resolve, 1000));
    }
    
    // 6. 监控交易执行
    logger.info('6. Monitoring Trade Execution...');
    logger.info('   (Monitoring for 30 seconds...)');
    
    let monitorCount = 0;
    const monitorInterval = setInterval(() => {
      monitorCount++;
      
      const status = engine.getStatus();
      const activeOrders = engine.getActiveOrders();
      const positions = engine.getPositions();
      
      logger.info(`   [${monitorCount * 3}s] Active Orders: ${activeOrders.length}, Positions: ${positions.length}`);
      
      if (activeOrders.length > 0) {
        activeOrders.forEach(order => {
          logger.info(`      Order ${order.orderId}: ${order.side} ${order.amount} @ ${order.price}`);
        });
      }
      
      if (positions.length > 0) {
        positions.forEach(position => {
          logger.info(`      Position ${position.marketId}: ${position.side} ${position.amount} (Avg: ${position.averagePrice})`);
        });
      }
      
    }, 3000);
    
    // 运行30秒
    await new Promise(resolve => setTimeout(resolve, 30000));
    clearInterval(monitorInterval);
    
    // 7. 获取风险报告
    logger.info('7. Getting Risk Report...');
    const riskReport = await engine.getRiskReport();
    
    if (riskReport) {
      logger.info(`   Daily PnL: $${riskReport.dailyPnL.toFixed(2)}`);
      logger.info(`   Total Trades: ${riskReport.totalTrades}`);
      logger.info(`   Win Rate: ${riskReport.winRate.toFixed(1)}%`);
      logger.info(`   Consecutive Losses: ${riskReport.consecutiveLosses}`);
    }
    
    // 8. 获取最终状态
    logger.info('8. Final Status...');
    const finalStatus = engine.getStatus();
    logger.info(`   Active Orders: ${finalStatus.activeOrders}`);
    logger.info(`   Queued Signals: ${finalStatus.queuedSignals}`);
    logger.info(`   Positions: ${finalStatus.positions.length}`);
    
    // 9. 停止引擎
    logger.info('9. Stopping Trading Engine...');
    await engine.stop();
    
    logger.info('===========================================');
    logger.info('✅ Demo completed successfully!');
    logger.info('');
    logger.info('📋 Next Steps:');
    logger.info('   1. Set your PRIVATE_KEY in .env file');
    logger.info('   2. Configure risk parameters for production');
    logger.info('   3. Integrate with your AI agent system');
    logger.info('   4. Start with small test trades');
    logger.info('   5. Monitor performance and adjust strategies');
    
  } catch (error) {
    logger.error('❌ Demo failed:', error.message);
    logger.error(error.stack);
    process.exit(1);
  }
}

// 运行演示
if (require.main === module) {
  runDemo().catch(error => {
    logger.error('Unhandled error:', error);
    process.exit(1);
  });
}

module.exports = { runDemo, demoConfig, demoSignals };