const { ethers } = require('ethers');
const axios = require('axios');
const winston = require('winston');
const crypto = require('crypto');

// 配置日志
const logger = winston.createLogger({
  level: 'info',
  format: winston.format.combine(
    winston.format.timestamp(),
    winston.format.json()
  ),
  transports: [
    new winston.transports.File({ filename: 'logs/error.log', level: 'error' }),
    new winston.transports.File({ filename: 'logs/combined.log' }),
    new winston.transports.Console({
      format: winston.format.simple()
    })
  ]
});

class PolymarketClient {
  constructor(config) {
    this.config = {
      rpcUrl: config.rpcUrl || 'https://polygon-rpc.com',
      polymarketApiUrl: config.polymarketApiUrl || 'https://gamma-api.polymarket.com',
      chainId: config.chainId || 137, // Polygon Mainnet
      ...config
    };

    // 安全初始化私钥
    this.privateKey = this._secureLoadPrivateKey(config.privateKey);
    
    // 初始化provider和signer
    this.provider = new ethers.JsonRpcProvider(this.config.rpcUrl);
    this.wallet = new ethers.Wallet(this.privateKey, this.provider);
    
    // 初始化HTTP客户端
    this.httpClient = axios.create({
      baseURL: this.config.polymarketApiUrl,
      timeout: 30000,
      headers: {
        'Content-Type': 'application/json',
        'User-Agent': 'Polymarket-Trading-System/1.0.0'
      }
    });

    // 合约地址（Polymarket主要合约）
    this.contracts = {
      conditionalTokens: '0x4D97DCd97eC945f40cF65F87097ACe5EA0476045',
      collateralToken: '0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174', // USDC on Polygon
      polymarketExchange: '0x4bFb41d5B3570DeFd03C39a9A4D8dE6Bd8B8982E'
    };

    logger.info('PolymarketClient initialized', {
      address: this.wallet.address,
      network: this.config.chainId
    });
  }

  /**
   * 安全加载私钥
   */
  _secureLoadPrivateKey(privateKey) {
    if (!privateKey) {
      throw new Error('Private key is required');
    }

    // 从环境变量或文件加载
    if (privateKey.startsWith('env:')) {
      const envVar = privateKey.substring(4);
      const key = process.env[envVar];
      if (!key) {
        throw new Error(`Environment variable ${envVar} not found`);
      }
      return key;
    }

    // 如果是文件路径
    if (privateKey.startsWith('file:')) {
      const fs = require('fs');
      const path = require('path');
      const filePath = privateKey.substring(5);
      try {
        return fs.readFileSync(path.resolve(filePath), 'utf8').trim();
      } catch (error) {
        throw new Error(`Failed to read private key file: ${error.message}`);
      }
    }

    // 直接使用私钥字符串
    return privateKey;
  }

  /**
   * 获取市场信息
   */
  async getMarket(marketId) {
    try {
      const response = await this.httpClient.get(`/markets/${marketId}`);
      return response.data;
    } catch (error) {
      logger.error('Failed to get market info', { marketId, error: error.message });
      throw error;
    }
  }

  /**
   * 获取订单簿
   */
  async getOrderBook(marketId) {
    try {
      const response = await this.httpClient.get(`/markets/${marketId}/orderbook`);
      return response.data;
    } catch (error) {
      logger.error('Failed to get order book', { marketId, error: error.message });
      throw error;
    }
  }

  /**
   * 获取账户余额
   */
  async getBalance() {
    try {
      // USDC余额
      const usdcContract = new ethers.Contract(
        this.contracts.collateralToken,
        ['function balanceOf(address) view returns (uint256)'],
        this.provider
      );
      
      const balance = await usdcContract.balanceOf(this.wallet.address);
      return ethers.formatUnits(balance, 6); // USDC有6位小数
    } catch (error) {
      logger.error('Failed to get balance', { error: error.message });
      throw error;
    }
  }

  /**
   * 创建限价单
   */
  async createLimitOrder(orderData) {
    try {
      // 验证订单数据
      this._validateOrderData(orderData);

      const {
        marketId,
        outcomeIndex,
        side, // 'buy' or 'sell'
        amount,
        price,
        expiration = Math.floor(Date.now() / 1000) + 3600 // 默认1小时过期
      } = orderData;

      logger.info('Creating limit order', {
        marketId,
        outcomeIndex,
        side,
        amount,
        price,
        expiration
      });

      // 1. 获取市场信息
      const market = await this.getMarket(marketId);
      
      // 2. 计算需要的代币数量
      const tokenAmount = this._calculateTokenAmount(amount, price, side);
      
      // 3. 检查余额
      const balance = await this.getBalance();
      if (parseFloat(balance) < tokenAmount) {
        throw new Error(`Insufficient balance. Need ${tokenAmount} USDC, have ${balance}`);
      }

      // 4. 构建订单数据
      const order = {
        maker: this.wallet.address,
        isBuy: side === 'buy',
        limitPrice: this._toWei(price, 18), // 18位小数精度
        amount: this._toWei(amount, 18),
        expiration,
        market: marketId,
        outcomeIndex,
        salt: crypto.randomBytes(32).toString('hex')
      };

      // 5. 签名订单
      const signature = await this._signOrder(order);
      
      // 6. 提交到Polymarket API
      const orderPayload = {
        ...order,
        signature,
        chainId: this.config.chainId
      };

      const response = await this.httpClient.post('/orders', orderPayload);
      
      logger.info('Limit order created successfully', {
        orderId: response.data.id,
        marketId,
        side,
        amount,
        price
      });

      return {
        success: true,
        orderId: response.data.id,
        transactionHash: response.data.txHash,
        order: response.data
      };

    } catch (error) {
      logger.error('Failed to create limit order', {
        orderData,
        error: error.message,
        stack: error.stack
      });
      throw error;
    }
  }

  /**
   * 创建市价单
   */
  async createMarketOrder(orderData) {
    try {
      // 验证订单数据
      this._validateOrderData(orderData);

      const {
        marketId,
        outcomeIndex,
        side, // 'buy' or 'sell'
        amount
      } = orderData;

      logger.info('Creating market order', {
        marketId,
        outcomeIndex,
        side,
        amount
      });

      // 1. 获取订单簿
      const orderBook = await this.getOrderBook(marketId);
      
      // 2. 计算最佳价格和可执行数量
      const { bestPrice, executableAmount } = this._calculateMarketPrice(
        orderBook,
        side,
        amount
      );

      if (executableAmount < amount) {
        logger.warn('Insufficient liquidity for market order', {
          requested: amount,
          executable: executableAmount
        });
        // 部分执行或取消
        if (executableAmount === 0) {
          throw new Error('No liquidity available for market order');
        }
      }

      // 3. 使用最佳价格创建限价单（模拟市价单）
      const limitOrderData = {
        ...orderData,
        price: bestPrice,
        amount: Math.min(amount, executableAmount)
      };

      return await this.createLimitOrder(limitOrderData);

    } catch (error) {
      logger.error('Failed to create market order', {
        orderData,
        error: error.message,
        stack: error.stack
      });
      throw error;
    }
  }

  /**
   * 取消订单
   */
  async cancelOrder(orderId) {
    try {
      logger.info('Cancelling order', { orderId });

      const response = await this.httpClient.delete(`/orders/${orderId}`, {
        data: {
          canceller: this.wallet.address,
          chainId: this.config.chainId
        }
      });

      logger.info('Order cancelled successfully', { orderId });
      
      return {
        success: true,
        orderId,
        transactionHash: response.data.txHash
      };

    } catch (error) {
      logger.error('Failed to cancel order', {
        orderId,
        error: error.message
      });
      throw error;
    }
  }

  /**
   * 获取订单状态
   */
  async getOrderStatus(orderId) {
    try {
      const response = await this.httpClient.get(`/orders/${orderId}`);
      return response.data;
    } catch (error) {
      logger.error('Failed to get order status', { orderId, error: error.message });
      throw error;
    }
  }

  /**
   * 获取交易历史
   */
  async getTradeHistory(marketId, limit = 100) {
    try {
      const response = await this.httpClient.get(`/markets/${marketId}/trades`, {
        params: { limit }
      });
      return response.data;
    } catch (error) {
      logger.error('Failed to get trade history', { marketId, error: error.message });
      throw error;
    }
  }

  /**
   * 验证订单数据
   */
  _validateOrderData(orderData) {
    const requiredFields = ['marketId', 'outcomeIndex', 'side', 'amount'];
    const missingFields = requiredFields.filter(field => !orderData[field]);
    
    if (missingFields.length > 0) {
      throw new Error(`Missing required fields: ${missingFields.join(', ')}`);
    }

    if (!['buy', 'sell'].includes(orderData.side)) {
      throw new Error('Side must be either "buy" or "sell"');
    }

    if (orderData.amount <= 0) {
      throw new Error('Amount must be greater than 0');
    }

    if (orderData.price && orderData.price <= 0) {
      throw new Error('Price must be greater than 0');
    }
  }

  /**
   * 计算代币数量
   */
  _calculateTokenAmount(amount, price, side) {
    // 对于买单：需要 amount * price 的USDC
    // 对于卖单：需要 amount 的代币（已经持有）
    if (side === 'buy') {
      return amount * price;
    }
    return 0; // 卖单不需要USDC，只需要代币
  }

  /**
   * 计算市价单的最佳价格
   */
  _calculateMarketPrice(orderBook, side, amount) {
    const orders = side === 'buy' ? orderBook.asks : orderBook.bids;
    
    let remainingAmount = amount;
    let totalCost = 0;
    let weightedPrice = 0;

    for (const order of orders) {
      if (remainingAmount <= 0) break;

      const orderAmount = Math.min(remainingAmount, order.amount);
      totalCost += orderAmount * order.price;
      remainingAmount -= orderAmount;
    }

    if (totalCost > 0) {
      weightedPrice = totalCost / Math.min(amount, amount - remainingAmount);
    }

    return {
      bestPrice: weightedPrice || (side === 'buy' ? orderBook.asks[0]?.price : orderBook.bids[0]?.price) || 0,
      executableAmount: amount - remainingAmount
    };
  }

  /**
   * 转换为wei单位
   */
  _toWei(amount, decimals) {
    return ethers.parseUnits(amount.toString(), decimals).toString();
  }

  /**
   * 从wei单位转换
   */
  _fromWei(amount, decimals) {
    return ethers.formatUnits(amount, decimals);
  }

  /**
   * 签名订单
   */
  async _signOrder(order) {
    try {
      // 创建订单哈希
      const orderHash = this._hashOrder(order);
      
      // 签名哈希
      const signature = await this.wallet.signMessage(ethers.getBytes(orderHash));
      
      return signature;
    } catch (error) {
      logger.error('Failed to sign order', { error: error.message });
      throw error;
    }
  }

  /**
   * 计算订单哈希
   */
  _hashOrder(order) {
    const types = [
      'address',  // maker
      'bool',     // isBuy
      'uint256',  // limitPrice
      'uint256',  // amount
      'uint256',  // expiration
      'address',  // market
      'uint256',  // outcomeIndex
      'bytes32'   // salt
    ];

    const values = [
      order.maker,
      order.isBuy,
      order.limitPrice,
      order.amount,
      order.expiration,
      order.market,
      order.outcomeIndex,
      ethers.hexlify(ethers.toBeArray(order.salt))
    ];

    const encoded = ethers.AbiCoder.defaultAbiCoder().encode(types, values);
    return ethers.keccak256(encoded);
  }

  /**
   * 安全关闭连接
   */
  async disconnect() {
    logger.info('Disconnecting PolymarketClient');
    // 清理资源
    this.provider = null;
    this.wallet = null;
    this.privateKey = null;
  }
}

module.exports = PolymarketClient;