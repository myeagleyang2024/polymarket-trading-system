  /**
   * 处理信号队列
   */
  async _processSignalQueue() {
    while (this.isRunning) {
      if (this.signalQueue.length > 0) {
        const signal = this.signalQueue.shift();
        
        try {
          signal.status = 'processing';
          const result = await this.executeSignal(signal);
          
          if (result.success) {
            signal.status = 'executed';
            signal.executedAt = new Date().toISOString();
            signal.orderId = result.orderId;
          } else {
            signal.status = 'failed';
            signal.error = result.error;
            signal.failedAt = new Date().toISOString();
          }
          
          // 可以在这里添加信号处理完成后的回调
          
        } catch (error) {
          logger.error('Error processing signal from queue', {
            signalId: signal.id,
            error: error.message
          });
          
          signal.status = 'error';
          signal.error = error.message;
          signal.failedAt = new Date().toISOString();
        }
      }
      
      // 短暂等待避免CPU占用过高
      await new Promise(resolve => setTimeout(resolve, 100));
    }
  }

  /**
   * 健康检查
   */
  async _healthCheck() {
    try {
      // 检查客户端连接
      const balance = await this.client.getBalance();
      
      // 检查Redis连接
      // 这里可以添加更多健康检查
      
      this.isHealthy = true;
      
      logger.debug('Health check passed', { balance });
      
    } catch (error) {
      this.isHealthy = false;
      logger.error('Health check failed', { error: error.message });
    }
  }

  /**
   * 获取引擎状态
   */
  getStatus() {
    return {
      isRunning: this.isRunning,
      isHealthy: this.isHealthy,
      activeOrders: this.activeOrders.size,
      queuedSignals: this.signalQueue.length,
      positions: Array.from(this.positions.values()),
      walletAddress: this.client.wallet.address,
      timestamp: new Date().toISOString()
    };
  }

  /**
   * 获取风险报告
   */
  async getRiskReport() {
    return await this.riskManager.getRiskReport();
  }

  /**
   * 获取活跃订单
   */
  getActiveOrders() {
    return Array.from(this.activeOrders.values());
  }

  /**
   * 获取仓位
   */
  getPositions() {
    return Array.from(this.positions.values());
  }

  /**
   * 手动创建订单（用于测试或手动干预）
   */
  async createManualOrder(orderData) {
    try {
      // 风险检查
      const riskCheck = await this.riskManager.checkTradeAllowed(orderData);
      if (!riskCheck.allowed) {
        throw new Error(`Risk check failed: ${riskCheck.reasons.join(', ')}`);
      }

      let result;
      if (orderData.orderType === 'market') {
        result = await this.client.createMarketOrder(orderData);
      } else {
        result = await this.client.createLimitOrder(orderData);
      }

      // 记录订单执行
      await this.riskManager.recordOrderExecution();

      return result;

    } catch (error) {
      logger.error('Error creating manual order', { orderData, error: error.message });
      throw error;
    }
  }

  /**
   * 手动取消订单
   */
  async cancelManualOrder(orderId) {
    try {
      const result = await this.client.cancelOrder(orderId);
      
      // 从活跃订单中移除
      if (this.activeOrders.has(orderId)) {
        this.activeOrders.delete(orderId);
      }

      return result;

    } catch (error) {
      logger.error('Error cancelling manual order', { orderId, error: error.message });
      throw error;
    }
  }
}

module.exports = TradingEngine;