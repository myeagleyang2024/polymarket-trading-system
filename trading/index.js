#!/usr/bin/env node

require('dotenv').config();
const express = require('express');
const cors = require('cors');
const helmet = require('helmet');
const winston = require('winston');
const TradingEngine = require('./src/TradingEngine');

// 配置日志
const logger = winston.createLogger({
  level: process.env.LOG_LEVEL || 'info',
  format: winston.format.combine(
    winston.format.timestamp(),
    winston.format.json()
  ),
  transports: [
    new winston.transports.File({ filename: 'logs/error.log', level: 'error' }),
    new winston.transports.File({ filename: 'logs/combined.log' }),
    new winston.transports.Console({
      format: winston.format.combine(
        winston.format.colorize(),
        winston.format.simple()
      )
    })
  ]
});

// 创建Express应用
const app = express();
const PORT = process.env.PORT || 3000;

// 中间件
app.use(helmet());
app.use(cors());
app.use(express.json({ limit: '10mb' }));
app.use(express.urlencoded({ extended: true }));

// 请求日志中间件
app.use((req, res, next) => {
  logger.info('HTTP Request', {
    method: req.method,
    url: req.url,
    ip: req.ip,
    userAgent: req.get('User-Agent')
  });
  next();
});

// 配置
const config = {
  polymarket: {
    rpcUrl: process.env.RPC_URL || 'https://polygon-rpc.com',
    polymarketApiUrl: process.env.POLYMARKET_API_URL || 'https://gamma-api.polymarket.com',
    chainId: parseInt(process.env.CHAIN_ID) || 137,
    privateKey: process.env.PRIVATE_KEY // 从环境变量加载私钥
  },
  risk: {
    maxPositionPerMarket: parseFloat(process.env.MAX_POSITION_PER_MARKET) || 10000,
    maxTotalExposure: parseFloat(process.env.MAX_TOTAL_EXPOSURE) || 50000,
    stopLossPercentage: parseFloat(process.env.STOP_LOSS_PERCENTAGE) || 0.10,
    maxDailyLoss: parseFloat(process.env.MAX_DAILY_LOSS) || 0.20,
    maxConsecutiveLosses: parseInt(process.env.MAX_CONSECUTIVE_LOSSES) || 5,
    maxOrdersPerMinute: parseInt(process.env.MAX_ORDERS_PER_MINUTE) || 10,
    minProfitMargin: parseFloat(process.env.MIN_PROFIT_MARGIN) || 0.02,
    minRiskRewardRatio: parseFloat(process.env.MIN_RISK_REWARD_RATIO) || 1.5,
    redisUrl: process.env.REDIS_URL || 'redis://localhost:6379',
    initialCapital: parseFloat(process.env.INITIAL_CAPITAL) || 10000
  },
  trading: {
    defaultOrderType: process.env.DEFAULT_ORDER_TYPE || 'limit',
    minConfidence: parseFloat(process.env.MIN_CONFIDENCE) || 0.7,
    minRiskReward: parseFloat(process.env.MIN_RISK_REWARD) || 1.5,
    monitorInterval: parseInt(process.env.MONITOR_INTERVAL) || 5000
  }
};

// 初始化交易引擎
let tradingEngine;

async function initializeEngine() {
  try {
    // 验证必要环境变量
    if (!process.env.PRIVATE_KEY) {
      throw new Error('PRIVATE_KEY environment variable is required');
    }

    logger.info('Initializing Trading Engine...');
    
    tradingEngine = new TradingEngine(config);
    
    // 启动引擎
    await tradingEngine.start();
    
    logger.info('Trading Engine initialized and started successfully');
    
    return tradingEngine;
    
  } catch (error) {
    logger.error('Failed to initialize Trading Engine', { error: error.message });
    process.exit(1);
  }
}

// API路由

// 健康检查
app.get('/health', (req, res) => {
  if (!tradingEngine) {
    return res.status(503).json({ status: 'initializing' });
  }
  
  const status = tradingEngine.getStatus();
  res.json({
    status: 'ok',
    engine: status,
    timestamp: new Date().toISOString()
  });
});

// 接收交易信号
app.post('/api/v1/signals', async (req, res) => {
  try {
    if (!tradingEngine) {
      return res.status(503).json({ error: 'Trading engine not ready' });
    }

    const signal = req.body;
    
    const result = await tradingEngine.receiveSignal(signal);
    
    if (result.success) {
      res.status(202).json(result);
    } else {
      res.status(400).json(result);
    }
    
  } catch (error) {
    logger.error('Error processing signal', { error: error.message });
    res.status(500).json({ error: 'Internal server error' });
  }
});

// 获取引擎状态
app.get('/api/v1/status', (req, res) => {
  if (!tradingEngine) {
    return res.status(503).json({ error: 'Trading engine not ready' });
  }
  
  const status = tradingEngine.getStatus();
  res.json(status);
});

// 获取风险报告
app.get('/api/v1/risk-report', async (req, res) => {
  try {
    if (!tradingEngine) {
      return res.status(503).json({ error: 'Trading engine not ready' });
    }
    
    const report = await tradingEngine.getRiskReport();
    res.json(report);
    
  } catch (error) {
    logger.error('Error getting risk report', { error: error.message });
    res.status(500).json({ error: 'Internal server error' });
  }
});

// 获取活跃订单
app.get('/api/v1/orders/active', (req, res) => {
  if (!tradingEngine) {
    return res.status(503).json({ error: 'Trading engine not ready' });
  }
  
  const orders = tradingEngine.getActiveOrders();
  res.json(orders);
});

// 获取仓位
app.get('/api/v1/positions', (req, res) => {
  if (!tradingEngine) {
    return res.status(503).json({ error: 'Trading engine not ready' });
  }
  
  const positions = tradingEngine.getPositions();
  res.json(positions);
});

// 手动创建订单（用于测试）
app.post('/api/v1/orders/manual', async (req, res) => {
  try {
    if (!tradingEngine) {
      return res.status(503).json({ error: 'Trading engine not ready' });
    }

    const orderData = req.body;
    
    // 验证必要字段
    const requiredFields = ['marketId', 'side', 'amount'];
    const missingFields = requiredFields.filter(field => !orderData[field]);
    
    if (missingFields.length > 0) {
      return res.status(400).json({
        error: `Missing required fields: ${missingFields.join(', ')}`
      });
    }

    const result = await tradingEngine.createManualOrder(orderData);
    res.json(result);
    
  } catch (error) {
    logger.error('Error creating manual order', { error: error.message });
    res.status(400).json({ error: error.message });
  }
});

// 取消订单
app.delete('/api/v1/orders/:orderId', async (req, res) => {
  try {
    if (!tradingEngine) {
      return res.status(503).json({ error: 'Trading engine not ready' });
    }

    const { orderId } = req.params;
    
    const result = await tradingEngine.cancelManualOrder(orderId);
    res.json(result);
    
  } catch (error) {
    logger.error('Error cancelling order', { error: error.message });
    res.status(400).json({ error: error.message });
  }
});

// 错误处理中间件
app.use((err, req, res, next) => {
  logger.error('Unhandled error', {
    error: err.message,
    stack: err.stack,
    url: req.url,
    method: req.method
  });
  
  res.status(500).json({
    error: 'Internal server error',
    message: process.env.NODE_ENV === 'development' ? err.message : undefined
  });
});

// 404处理
app.use((req, res) => {
  res.status(404).json({ error: 'Not found' });
});

// 启动服务器
async function startServer() {
  try {
    // 初始化交易引擎
    await initializeEngine();
    
    // 启动HTTP服务器
    app.listen(PORT, () => {
      logger.info(`Trading Engine API server running on port ${PORT}`);
      logger.info(`Health check: http://localhost:${PORT}/health`);
      logger.info(`API documentation available at: http://localhost:${PORT}/api/v1/status`);
    });
    
  } catch (error) {
    logger.error('Failed to start server', { error: error.message });
    process.exit(1);
  }
}

// 优雅关闭
process.on('SIGINT', async () => {
  logger.info('Received SIGINT, shutting down gracefully...');
  
  if (tradingEngine) {
    await tradingEngine.stop();
  }
  
  logger.info('Shutdown complete');
  process.exit(0);
});

process.on('SIGTERM', async () => {
  logger.info('Received SIGTERM, shutting down gracefully...');
  
  if (tradingEngine) {
    await tradingEngine.stop();
  }
  
  logger.info('Shutdown complete');
  process.exit(0);
});

// 未捕获的异常处理
process.on('uncaughtException', (error) => {
  logger.error('Uncaught exception', { error: error.message, stack: error.stack });
  process.exit(1);
});

process.on('unhandledRejection', (reason, promise) => {
  logger.error('Unhandled promise rejection', { reason: reason?.message || reason });
});

// 启动应用
startServer();