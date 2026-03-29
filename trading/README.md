# Polymarket 自动交易系统

一个完整的Polymarket自动交易系统，支持限价单、市价单、风险管理，并与OpenClaw AI Agent系统集成。

## 🚀 快速开始

### 环境要求
- Node.js >= 18.0.0
- Redis >= 6.0
- npm or yarn

### 安装步骤

1. **克隆项目**
```bash
git clone <repository-url>
cd polymarket-trading/trading
```

2. **安装依赖**
```bash
npm install
```

3. **配置环境变量**
```bash
cp .env.example .env
# 编辑.env文件，设置你的私钥和其他配置
```

4. **启动Redis**
```bash
# 使用Docker
docker run -d -p 6379:6379 redis:alpine

# 或者本地安装
redis-server
```

5. **启动交易引擎**
```bash
npm start
```

6. **运行演示**
```bash
node examples/demo.js
```

## 📁 项目结构

```
src/
├── PolymarketClient.js    # Polymarket API客户端
├── RiskManager.js         # 风险管理模块
└── TradingEngine.js       # 交易引擎核心

examples/
├── demo.js               # 演示脚本
└── test-signal.json     # 测试信号示例

index.js                  # 主入口文件
package.json             # 依赖配置
.env.example             # 环境变量模板
```

## 🔧 核心功能

### 1. 订单管理
- **限价单**：指定价格下单
- **市价单**：按市场最优价下单
- **订单取消**：取消未成交订单
- **订单状态查询**：实时监控订单状态

### 2. 风险管理
- **仓位限制**：单个市场和总风险暴露限制
- **止损止盈**：自动触发止损止盈
- **交易频率限制**：防止过度交易
- **连续亏损控制**：自动暂停交易

### 3. 信号处理
- **信号队列**：异步处理交易信号
- **信号验证**：验证信号格式和质量
- **优先级处理**：按优先级执行信号
- **结果记录**：记录交易结果和统计

### 4. 监控和报告
- **健康检查**：定期检查系统状态
- **风险报告**：生成风险统计报告
- **交易历史**：记录所有交易历史
- **性能指标**：监控系统性能

## 🔒 安全特性

### 私钥安全
```javascript
// 支持多种私钥存储方式
privateKey: process.env.PRIVATE_KEY           // 环境变量
privateKey: 'env:MY_PRIVATE_KEY'              // 引用环境变量
privateKey: 'file:/path/to/private.key'       // 文件存储
```

### 交易安全
- 余额检查防止透支
- 价格验证防止异常订单
- 数量验证防止过大订单
- 过期时间防止长期挂单

### API安全
- HTTPS加密通信
- API密钥验证（可选）
- 请求速率限制
- 输入验证和清理

## 📡 API接口

### 健康检查
```bash
GET http://localhost:3000/health
```

### 发送交易信号
```bash
POST http://localhost:3000/api/v1/signals
Content-Type: application/json

{
  "market_id": "clnb0ol2q0000l308kz8p1q2k",
  "trading_signal": {
    "signal": "BUY",
    "confidence": 0.85,
    "entry_price": 0.65,
    "position_size": 100
  }
}
```

### 获取状态
```bash
GET http://localhost:3000/api/v1/status
```

### 获取风险报告
```bash
GET http://localhost:3000/api/v1/risk-report
```

## 🔄 与Go Agent系统集成

### 方式1：HTTP API集成
```go
// Go代码调用交易引擎
client := NewTradingClient("http://localhost:3000", "api-key")

signal := &agents.TradingSignal{
    MarketID: "market_001",
    Signal: "BUY",
    Confidence: 0.85,
    EntryPrice: 0.65,
    PositionSize: 1000,
}

err := client.SendTradingSignal(context.Background(), signal)
```

### 方式2：Redis消息队列
```javascript
// Node.js监听Redis频道
const redis = require('redis');
const subscriber = redis.createClient();

subscriber.subscribe('trading:signals', (message) => {
    const signal = JSON.parse(message);
    tradingEngine.receiveSignal(signal);
});
```

### 方式3：直接函数调用
```javascript
// 在同一个Node.js进程中
const tradingEngine = require('./src/TradingEngine');

// 直接调用
tradingEngine.receiveSignal(signal);
```

## ⚙️ 配置说明

### 必需配置
```env
PRIVATE_KEY=0x你的私钥
RPC_URL=https://polygon-rpc.com
CHAIN_ID=137
```

### 风险配置
```env
MAX_POSITION_PER_MARKET=10000
MAX_TOTAL_EXPOSURE=50000
STOP_LOSS_PERCENTAGE=0.10
MAX_DAILY_LOSS=0.20
```

### 交易配置
```env
DEFAULT_ORDER_TYPE=limit
MIN_CONFIDENCE=0.7
MIN_RISK_REWARD=1.5
```

## 🧪 测试

### 单元测试
```bash
npm test
```

### 集成测试
```bash
# 启动测试环境
docker-compose -f docker-compose.test.yml up

# 运行测试
npm run test:integration
```

### 模拟交易
```bash
# 使用测试网
CHAIN_ID=80001 npm start

# 发送测试信号
node examples/send-test-signal.js
```

## 🚀 部署

### 开发环境
```bash
npm run dev
```

### 生产环境
```bash
# 使用PM2
npm install -g pm2
pm2 start index.js --name trading-engine

# 使用Docker
docker build -t polymarket-trading .
docker run -d -p 3000:3000 polymarket-trading
```

### Kubernetes
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: trading-engine
spec:
  replicas: 3
  template:
    spec:
      containers:
      - name: trading-engine
        image: polymarket/trading-engine:latest
        env:
        - name: PRIVATE_KEY
          valueFrom:
            secretKeyRef:
              name: trading-secrets
              key: privateKey
```

## 📊 监控和日志

### 日志配置
```javascript
// 日志级别：error, warn, info, debug
LOG_LEVEL=info

// 日志文件
logs/
├── error.log      # 错误日志
├── combined.log   # 所有日志
└── trading.log    # 交易日志
```

### 性能监控
- **Prometheus指标**：`/metrics`端点
- **健康检查**：`/health`端点
- **交易统计**：Redis存储
- **错误追踪**：Sentry集成

## 🔮 路线图

### 短期计划
- [ ] 添加更多订单类型（冰山订单、TWAP）
- [ ] 实现回测系统
- [ ] 添加WebSocket实时数据
- [ ] 优化性能监控

### 长期计划
- [ ] 跨市场套利
- [ ] 机器学习风险模型
- [ ] 社交交易功能
- [ ] 移动端应用

## 🤝 贡献

### 开发指南
1. Fork项目
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

### 代码规范
- 使用ESLint进行代码检查
- 编写单元测试
- 添加文档注释
- 遵循提交信息规范

## 📄 许可证

MIT License - 详见LICENSE文件

## 📞 支持

- 问题报告：[GitHub Issues](https://github.com/your-repo/issues)
- 文档：[项目Wiki](https://github.com/your-repo/wiki)
- 讨论：[Discord频道](https://discord.gg/your-channel)

## 🙏 致谢

感谢以下开源项目：
- [ethers.js](https://docs.ethers.org/) - 以太坊库
- [Polymarket](https://polymarket.com/) - 预测市场平台
- [OpenClaw](https://openclaw.ai/) - AI Agent框架

---

**注意**：交易有风险，使用前请充分测试。建议先在测试网进行充分测试，再使用真实资金交易。