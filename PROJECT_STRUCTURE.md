# 项目目录结构

polymarket-trading/
├── README.md
├── docker-compose.yml
├── Makefile
├── .env.example
│
├── cmd/                          # 应用入口
│   ├── api/                      # API网关
│   │   ├── main.go
│   │   └── handlers/
│   │       ├── trade.go
│   │       ├── market.go
│   │       └── health.go
│   ├── scheduler/                # 调度中心
│   │   ├── main.go
│   │   ├── scheduler.go
│   │   └── queue.go
│   └── worker/                   # 工作进程
│       └── main.go
│
├── internal/                     # 内部包
│   ├── api/                      # API层
│   │   ├── middleware/
│   │   │   ├── auth.go
│   │   │   ├── ratelimit.go
│   │   │   └── cors.go
│   │   ├── router.go
│   │   └── server.go
│   │
│   ├── market/                   # 行情服务
│   │   ├── client/               # 行情客户端
│   │   │   ├── websocket.go
│   │   │   └── api.go
│   │   ├── processor/            # 行情处理器
│   │   │   ├── handler.go
│   │   │   └── storage.go
│   │   ├── types.go
│   │   └── service.go
│   │
│   ├── decision/                 # 决策模块
│   │   ├── agent.go              # OpenClaw Agent定义
│   │   ├── strategies/           # 策略实现
│   │   │   ├── mean_reversion.go
│   │   │   ├── momentum.go
│   │   │   └── arbitrage.go
│   │   └── context.go
│   │
│   ├── risk/                     # 风控模块
│   │   ├── engine.go
│   │   ├── rules/
│   │   │   ├── position_limit.go
│   │   │   ├── drawdown_limit.go
│   │   │   └── volatility_limit.go
│   │   └── types.go
│   │
│   ├── scheduler/                # 调度器
│   │   ├── dispatcher.go
│   │   ├── task.go
│   │   └── monitor.go
│   │
│   ├── execution/                # 执行层
│   │   ├── client/               # 链上客户端
│   │   │   ├── ethereum.go
│   │   │   └── types.go
│   │   ├── order.go
│   │   └── transaction.go
│   │
│   ├── storage/                  # 存储层
│   │   ├── db/
│   │   │   ├── postgres.go
│   │   │   └── migrations/
│   │   │       └── 000001_init.sql
│   │   ├── cache/
│   │   │   └── redis.go
│   │   └── models/
│   │       ├── market.go
│   │       ├── order.go
│   │       └── trade.go
│   │
│   ├── monitoring/               # 监控
│   │   ├── metrics.go
│   │   ├── logger.go
│   │   └── alert.go
│   │
│   └── config/                   # 配置
│       └── config.go
│
├── agents/                       # OpenClaw Agent定义
│   ├── README.md
│   ├── config.yaml
│   ├── agents/
│   │   ├── analyzer/             # 行情分析Agent
│   │   │   ├── agent.go
│   │   │   └── skill.md
│   │   │
│   │   ├── strategist/           # 策略Agent
│   │   │   ├── agent.go
│   │   │   └── skill.md
│   │   │
│   │   ├── risk_manager/         # 风控Agent
│   │   │   ├── agent.go
│   │   │   └── skill.md
│   │   │
│   │   └── executor/             # 执行Agent
│   │       ├── agent.go
│   │       └── skill.md
│   │
│   └── skills/                   # Agent技能
│       ├── market_analysis/
│       │   ├── SKILL.md
│       │   └── analysis.go
│       ├── strategy/
│       │   ├── SKILL.md
│       │   └── strategy.go
│       ├── risk_control/
│       │   ├── SKILL.md
│       │   └── risk.go
│       └── execution/
│           ├── SKILL.md
│           └── execute.go
│
├── scripts/                      # 脚本
│   ├── deploy.sh
│   ├── migrate.sh
│   └── test_data/
│       └── sample_orders.json
│
├── configs/                      # 配置文件
│   ├── go/
│   │   ├── api.yaml
│   │   ├── scheduler.yaml
│   │   └── worker.yaml
│   └── node/
│       ├── execution.yaml
│       └── ethers-config.js
│
├── tests/                        # 测试
│   ├── unit/
│   ├── integration/
│   └── e2e/
│
├── docs/                         # 文档
│   ├── architecture.md
│   ├── api.md
│   └── deployment.md
│
└── web/                          # 前端（可选）
    ├── package.json
    ├── src/
    │   ├── components/
    │   ├── pages/
    │   └── services/
    └── public/
