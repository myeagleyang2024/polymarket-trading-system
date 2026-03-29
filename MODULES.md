# 模块职责说明

## 1. API 网关层 (Go)

### 职责
- 提供 RESTful API 接口
- WebSocket 连接管理
- 身份验证与授权
- 请求限流与熔断
- CORS 配置
- 响应格式化

### 关键文件
- `cmd/api/main.go` - API服务入口
- `internal/api/router.go` - 路由配置
- `internal/api/server.go` - 服务器实现
- `internal/api/middleware/auth.go` - 身份验证
- `internal/api/middleware/ratelimit.go` - 限流

## 2. 行情服务 (Go)

### 职责
- 通过WebSocket获取Polymarket实时行情
- 行情数据处理与清洗
- 行情数据存储（数据库）
- 行情缓存（Redis）
- 行情历史记录
- 行情异常检测

### 关键文件
- `internal/market/client/websocket.go` - WebSocket客户端
- `internal/market/client/api.go` - REST API客户端
- `internal/market/processor/handler.go` - 行情处理器
- `internal/market/processor/storage.go` - 数据存储
- `internal/market/service.go` - 服务层

## 3. 决策Agent集群 (OpenClaw)

### 职责
- 行情分析与解读
- 策略计算与决策
- 风险评估
- 决策日志记录
- 决策质量评估

### Agent类型
- **行情分析Agent**: 负责分析市场数据，识别交易机会
- **策略Agent**: 负责计算最佳交易策略
- **风控Agent**: 负责评估决策风险
- **执行Agent**: 负责生成可执行的交易指令

### 关键文件
- `agents/agents/analyzer/agent.go` - 分析Agent定义
- `agents/agents/strategist/agent.go` - 策略Agent定义
- `agents/agents/risk_manager/agent.go` - 风控Agent定义
- `agents/skills/market_analysis/SKILL.md` - 分析技能
- `agents/skills/strategy/SKILL.md` - 策略技能
- `agents/skills/risk_control/SKILL.md` - 风控技能

## 4. 风控中心 (Go)

### 职责
- 实时风险监控
- 仓位限制检查
- 回撤限制检查
- 波动率限制检查
- 异常交易检测
- 风控规则配置

### 关键文件
- `internal/risk/engine.go` - 风控引擎
- `internal/risk/rules/position_limit.go` - 仓位限制规则
- `internal/risk/rules/drawdown_limit.go` - 回撤限制规则
- `internal/risk/rules/volatility_limit.go` - 波动率限制规则

## 5. 调度中心 (Go)

### 职责
- 任务分发与调度
- Agent状态管理
- 任务队列管理
- 日志聚合
- 系统监控
- 异常恢复

### 关键文件
- `cmd/scheduler/main.go` - 调度中心入口
- `internal/scheduler/dispatcher.go` - 任务分发器
- `internal/scheduler/task.go` - 任务定义
- `internal/scheduler/monitor.go` - 系统监控

## 6. 链上执行层 (Node.js)

### 职责
- 链上订单创建
- 链上订单取消
- 资金管理
- 交易签名
- 交易确认
- 事件监听与处理
- Gas优化

### 关键文件
- `cmd/worker/main.go` - Worker入口
- `internal/execution/client/ethereum.go` - 以太坊客户端
- `internal/execution/order.go` - 订单管理
- `internal/execution/transaction.go` - 交易处理

## 7. 存储层

### 数据库 (PostgreSQL)
- 行情数据存储
- 订单历史记录
- 交易记录
- 风控日志
- 用户配置

### 缓存 (Redis)
- 行情数据缓存
- 热点数据缓存
- 限流计数器
- 分布式锁

### 关键文件
- `internal/storage/db/postgres.go` - PostgreSQL客户端
- `internal/storage/cache/redis.go` - Redis客户端
- `internal/storage/models/` - 数据模型

## 8. 监控与日志 (Go)

### 职责
- 系统监控
- 指标收集
- 日志记录
- 告警通知
- 性能分析

### 关键文件
- `internal/monitoring/metrics.go` - 指标收集
- `internal/monitoring/logger.go` - 日志系统
- `internal/monitoring/alert.go` - 告警系统

## 9. 配置管理 (Go)

### 职责
- 配置加载
- 配置验证
- 环境变量管理
- 配置热更新

### 关键文件
- `internal/config/config.go` - 配置结构
- `configs/go/` - Go配置文件

## 10. 前端（可选）

### 职责
- 系统监控面板
- 交易管理界面
- 风控规则配置
- 实时行情展示
- 历史数据分析

### 技术栈
- React/Vue
- WebSocket实时通信
- Chart.js/D3.js

## 11. 脚本与工具

### 职责
- 部署脚本
- 数据迁移脚本
- 测试数据生成
- 系统维护工具

### 关键文件
- `scripts/deploy.sh` - 部署脚本
- `scripts/migrate.sh` - 数据迁移
- `tests/test_data/sample_orders.json` - 测试数据
