# 部署架构

## Docker Compose 配置

```yaml
version: '3.8'

services:
  # PostgreSQL Database
  postgres:
    image: postgres:15-alpine
    container_name: polymarket-postgres
    environment:
      POSTGRES_DB: polymarket
      POSTGRES_USER: polymarket_user
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./scripts/migrations:/docker-entrypoint-initdb.d
    networks:
      - polymarket-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U polymarket_user -d polymarket"]
      interval: 10s
      timeout: 5s
      retries: 5

  # Redis Cache
  redis:
    image: redis:7-alpine
    container_name: polymarket-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    networks:
      - polymarket-network
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5

  # API Gateway
  api-gateway:
    build:
      context: .
      dockerfile: docker/Dockerfile.api
    container_name: polymarket-api
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgresql://polymarket_user:${POSTGRES_PASSWORD}@postgres:5432/polymarket
      - REDIS_URL=redis://redis:6379
      - POLYMARKET_API_KEY=${POLYMARKET_API_KEY}
      - POLYMARKET_WS_URL=${POLYMARKET_WS_URL}
      - JWT_SECRET=${JWT_SECRET}
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - polymarket-network
    restart: unless-stopped

  # Market Service
  market-service:
    build:
      context: .
      dockerfile: docker/Dockerfile.market
    container_name: polymarket-market
    ports:
      - "8081:8081"
    environment:
      - DATABASE_URL=postgresql://polymarket_user:${POSTGRES_PASSWORD}@postgres:5432/polymarket
      - REDIS_URL=redis://redis:6379
      - POLYMARKET_WS_URL=${POLYMARKET_WS_URL}
      - POLYMARKET_API_KEY=${POLYMARKET_API_KEY}
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - polymarket-network
    restart: unless-stopped

  # Scheduler Service
  scheduler:
    build:
      context: .
      dockerfile: docker/Dockerfile.scheduler
    container_name: polymarket-scheduler
    ports:
      - "8082:8082"
    environment:
      - DATABASE_URL=postgresql://polymarket_user:${POSTGRES_PASSWORD}@postgres:5432/polymarket
      - REDIS_URL=redis://redis:6379
      - OPENCLAW_API_URL=${OPENCLAW_API_URL}
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - polymarket-network
    restart: unless-stopped

  # Risk Engine
  risk-engine:
    build:
      context: .
      dockerfile: docker/Dockerfile.risk
    container_name: polymarket-risk
    ports:
      - "8083:8083"
    environment:
      - DATABASE_URL=postgresql://polymarket_user:${POSTGRES_PASSWORD}@postgres:5432/polymarket
      - REDIS_URL=redis://redis:6379
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - polymarket-network
    restart: unless-stopped

  # OpenClaw Agents
  openclaw-analyzer:
    image: openclaw/openclaw:latest
    container_name: polymarket-analyzer
    volumes:
      - ./agents:/app/agents
    environment:
      - OPENCLAW_CONFIG=/app/agents/config.yaml
    networks:
      - polymarket-network
    restart: unless-stopped

  openclaw-strategist:
    image: openclaw/openclaw:latest
    container_name: polymarket-strategist
    volumes:
      - ./agents:/app/agents
    environment:
      - OPENCLAW_CONFIG=/app/agents/config.yaml
    networks:
      - polymarket-network
    restart: unless-stopped

  openclaw-risk-manager:
    image: openclaw/openclaw:latest
    container_name: polymarket-risk-manager
    volumes:
      - ./agents:/app/agents
    environment:
      - OPENCLAW_CONFIG=/app/agents/config.yaml
    networks:
      - polymarket-network
    restart: unless-stopped

  # Node.js Execution Workers
  worker-order:
    build:
      context: .
      dockerfile: docker/Dockerfile.worker
    container_name: polymarket-worker-order
    ports:
      - "3000:3000"
    environment:
      - ETHERSCAN_API_KEY=${ETHERSCAN_API_KEY}
      - PRIVATE_KEY=${PRIVATE_KEY}
      - RPC_URL=${RPC_URL}
      - CONTRACT_ADDRESS=${CONTRACT_ADDRESS}
    networks:
      - polymarket-network
    restart: unless-stopped

  # Monitoring
  prometheus:
    image: prom/prometheus:latest
    container_name: polymarket-prometheus
    ports:
      - "9090:9090"
    volumes:
      - ./configs/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    networks:
      - polymarket-network
    restart: unless-stopped

  grafana:
    image: grafana/grafana:latest
    container_name: polymarket-grafana
    ports:
      - "3001:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_PASSWORD}
    volumes:
      - grafana_data:/var/lib/grafana
      - ./configs/grafana/provisioning:/etc/grafana/provisioning
    networks:
      - polymarket-network
    restart: unless-stopped

  # Nginx Reverse Proxy
  nginx:
    image: nginx:alpine
    container_name: polymarket-nginx
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf
      - ./nginx/ssl:/etc/nginx/ssl
    depends_on:
      - api-gateway
    networks:
      - polymarket-network
    restart: unless-stopped

volumes:
  postgres_data:
  redis_data:
  prometheus_data:
  grafana_data:

networks:
  polymarket-network:
    driver: bridge
```

## 环境变量配置

```bash
# .env.example

# Database
POSTGRES_PASSWORD=your_secure_password
DATABASE_URL=postgresql://polymarket_user:your_secure_password@localhost:5432/polymarket

# Redis
REDIS_URL=redis://localhost:6379

# Polymarket API
POLYMARKET_API_KEY=your_api_key
POLYMARKET_WS_URL=wss://polymarket.com/ws

# OpenClaw
OPENCLAW_API_URL=http://localhost:8082
OPENCLAW_API_KEY=your_openclaw_key

# Node.js Execution
ETHERSCAN_API_KEY=your_etherscan_key
PRIVATE_KEY=your_wallet_private_key
RPC_URL=https://mainnet.infura.io/v3/YOUR_PROJECT_ID
CONTRACT_ADDRESS=0x...

# JWT
JWT_SECRET=your_jwt_secret

# Monitoring
GRAFANA_PASSWORD=admin

# Network
POLYMARKET_WS_URL=wss://polymarket.com/ws
```

## 部署步骤

### 1. 环境准备

```bash
# 安装Docker和Docker Compose
docker --version
docker-compose --version

# 克隆项目
git clone <repository-url>
cd polymarket-trading
```

### 2. 配置环境变量

```bash
# 复制环境变量模板
cp .env.example .env

# 编辑.env文件，填入实际配置
nano .env
```

### 3. 数据库迁移

```bash
# 运行数据库迁移
docker-compose exec postgres psql -U polymarket_user -d polymarket -f /docker-entrypoint-initdb.d/000001_init.sql
```

### 4. 构建和启动服务

```bash
# 构建所有服务
docker-compose build

# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f api-gateway
```

### 5. 验证部署

```bash
# 检查API是否正常运行
curl http://localhost:8080/health

# 检查数据库连接
docker-compose exec postgres psql -U polymarket_user -d polymarket -c "SELECT version();"

# 检查Redis
docker-compose exec redis redis-cli ping

# 检查Prometheus
curl http://localhost:9090/-/healthy
```

### 6. 访问监控面板

- **API**: http://localhost:8080
- **Grafana**: http://localhost:3001 (admin/admin)
- **Prometheus**: http://localhost:9090
- **Nginx**: http://localhost (反向代理)

## 生产环境部署

### 1. 使用Kubernetes

```bash
# 部署到K8s
kubectl apply -f k8s/
```

### 2. 负载均衡

```bash
# 使用Nginx Ingress Controller
kubectl apply -f k8s/ingress.yaml
```

### 3. 自动扩展

```yaml
# k8s/deployment.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: api-gateway-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: api-gateway
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
```

### 4. 备份与恢复

```bash
# 数据库备份
docker-compose exec postgres pg_dump -U polymarket_user polymarket > backup.sql

# 数据库恢复
docker-compose exec -T postgres psql -U polymarket_user polymarket < backup.sql
```

### 5. 监控告警

```yaml
# Prometheus告警规则
groups:
- name: polymarket-alerts
  rules:
  - alert: HighOrderLatency
    expr: order_latency_seconds > 10
    for: 5m
    annotations:
      summary: "High order latency detected"

  - alert: DatabaseConnectionFailed
    expr: database_connection_failed > 5
    for: 1m
    annotations:
      summary: "Database connection issues"
```

## 安全配置

### 1. SSL/TLS

```nginx
# nginx/ssl.conf
server {
    listen 443 ssl http2;
    server_name api.yourdomain.com;

    ssl_certificate /etc/nginx/ssl/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/key.pem;

    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;

    location / {
        proxy_pass http://api-gateway:8080;
    }
}
```

### 2. 防火墙

```bash
# 只开放必要端口
ufw allow 80/tcp
ufw allow 443/tcp
ufw allow 22/tcp
ufw deny 5432/tcp  # PostgreSQL不对外暴露
ufw deny 6379/tcp  # Redis不对外暴露
```

### 3. 安全加固

```bash
# 禁用root登录
ufw default deny incoming
ufw default allow outgoing

# 限制SSH访问
ufw allow from YOUR_IP to any port 22
```
