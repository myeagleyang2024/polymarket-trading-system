# Quick Start Guide

## 1. Prerequisites

```bash
# Install Docker and Docker Compose
docker --version
docker-compose --version

# Install Go 1.21+
go version

# Install Node.js 18+
node --version
npm --version
```

## 2. Clone and Setup

```bash
# Clone the repository
git clone <repository-url>
cd polymarket-trading

# Copy environment variables
cp .env.example .env

# Edit .env with your credentials
nano .env
```

## 3. Start Services

```bash
# Build and start all services
docker-compose up -d

# Check service status
docker-compose ps

# View logs
docker-compose logs -f api-gateway
```

## 4. Initialize Database

```bash
# Run migrations
docker-compose exec postgres psql -U polymarket_user -d polymarket -f /docker-entrypoint-initdb.d/000001_init.sql
```

## 5. Test the System

```bash
# Check API health
curl http://localhost:8080/health

# Get market data
curl http://localhost:8080/api/v1/markets

# Create a test order
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "market_id": "market_001",
    "side": "buy",
    "size": 100,
    "price": 0.5
  }'
```

## 6. Access Monitoring

- **Grafana**: http://localhost:3001 (admin/admin)
- **Prometheus**: http://localhost:9090
- **API Docs**: http://localhost:8080/docs

## 7. Stop Services

```bash
# Stop all services
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

## Troubleshooting

### Common Issues

1. **Database connection failed**
   ```bash
   docker-compose logs postgres
   ```

2. **Redis connection failed**
   ```bash
   docker-compose logs redis
   ```

3. **Service not starting**
   ```bash
   docker-compose logs <service-name>
   ```

4. **Port already in use**
   ```bash
   # Change ports in docker-compose.yml
   # or kill the process using the port
   lsof -i :8080
   kill -9 <PID>
   ```

## Next Steps

1. Configure OpenClaw Agents
2. Set up risk control rules
3. Test with demo data
4. Monitor system performance
5. Gradually increase trading volume

## Production Deployment

See `DEPLOYMENT.md` for production deployment guide.
