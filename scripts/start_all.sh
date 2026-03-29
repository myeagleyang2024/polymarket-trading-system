#!/bin/bash

# Polymarket整合交易系统启动脚本
# 启动所有组件：Redis, Node.js交易引擎, OpenClaw, 整合系统

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查命令是否存在
check_command() {
    if ! command -v $1 &> /dev/null; then
        log_error "命令 $1 未安装"
        exit 1
    fi
}

# 检查端口是否被占用
check_port() {
    if lsof -Pi :$1 -sTCP:LISTEN -t >/dev/null ; then
        return 0
    else
        return 1
    fi
}

# 等待服务启动
wait_for_service() {
    local host=$1
    local port=$2
    local timeout=$3
    local start_time=$(date +%s)
    
    log_info "等待服务 $host:$port 启动..."
    
    while ! nc -z $host $port; do
        sleep 1
        local current_time=$(date +%s)
        local elapsed=$((current_time - start_time))
        
        if [ $elapsed -ge $timeout ]; then
            log_error "服务 $host:$port 启动超时"
            return 1
        fi
    done
    
    log_success "服务 $host:$port 已启动"
    return 0
}

# 主函数
main() {
    log_info "开始启动Polymarket整合交易系统"
    log_info "========================================"
    
    # 检查必要命令
    check_command docker
    check_command node
    check_command npm
    check_command go
    check_command nc
    check_command lsof
    
    # 创建必要目录
    mkdir -p data/logs
    mkdir -p data/backtest
    
    # 1. 启动Redis
    log_info "1. 启动Redis..."
    if check_port 6379; then
        log_warning "Redis已在运行，跳过启动"
    else
        docker run -d --name polymarket-redis \
            -p 6379:6379 \
            redis:alpine \
            redis-server --appendonly yes
        
        wait_for_service localhost 6379 10
    fi
    
    # 2. 启动Node.js交易引擎
    log_info "2. 启动Node.js交易引擎..."
    if check_port 3000; then
        log_warning "交易引擎已在运行，跳过启动"
    else
        cd trading
        
        # 安装依赖
        if [ ! -d "node_modules" ]; then
            log_info "安装Node.js依赖..."
            npm install
        fi
        
        # 检查环境变量
        if [ ! -f ".env" ]; then
            log_warning "未找到.env文件，使用示例配置"
            cp .env.example .env
            echo "请编辑trading/.env文件设置PRIVATE_KEY"
        fi
        
        # 启动交易引擎
        log_info "启动交易引擎..."
        npm start &
        TRADING_PID=$!
        
        cd ..
        
        wait_for_service localhost 3000 30
    fi
    
    # 3. 启动OpenClaw服务
    log_info "3. 启动OpenClaw服务..."
    if check_port 8080; then
        log_warning "OpenClaw已在运行，跳过启动"
    else
        # 检查OpenClaw配置
        if [ ! -f "agents/config/agents_config.json" ]; then
            log_error "未找到OpenClaw配置文件"
            log_info "请先运行: cp agents/config/agents_config.json.example agents/config/agents_config.json"
            exit 1
        fi
        
        # 启动OpenClaw
        log_info "启动OpenClaw..."
        openclaw serve --config agents/config/agents_config.json &
        OPENCLAW_PID=$!
        
        wait_for_service localhost 8080 30
    fi
    
    # 4. 启动整合交易系统
    log_info "4. 启动整合交易系统..."
    if check_port 8081; then
        log_warning "整合系统已在运行，跳过启动"
    else
        # 检查Go依赖
        log_info "检查Go依赖..."
        cd cmd/integrated
        go mod download
        
        # 构建
        log_info "构建整合系统..."
        go build -o polymarket-integrated
        
        # 检查配置文件
        if [ ! -f "../../configs/integrated.yaml" ]; then
            log_warning "使用默认配置"
        fi
        
        # 启动整合系统
        log_info "启动整合系统..."
        ./polymarket-integrated &
        INTEGRATED_PID=$!
        
        cd ../..
        
        wait_for_service localhost 8081 30
    fi
    
    # 5. 显示状态
    log_info "5. 检查所有服务状态..."
    echo ""
    log_success "所有服务已启动完成！"
    echo ""
    echo "服务状态:"
    echo "----------------------------------------"
    echo "Redis:          http://localhost:6379"
    echo "交易引擎:       http://localhost:3000"
    echo "OpenClaw:       http://localhost:8080"
    echo "整合系统:       http://localhost:8081"
    echo ""
    echo "API端点:"
    echo "----------------------------------------"
    echo "健康检查:       curl http://localhost:8081/health"
    echo "系统状态:       curl http://localhost:8081/api/v1/status"
    echo "风险报告:       curl http://localhost:8081/api/v1/risk-report"
    echo "手动交易:       curl -X POST http://localhost:8081/api/v1/trade"
    echo ""
    echo "日志文件:"
    echo "----------------------------------------"
    echo "交易日志:       data/logs/trading_*.log"
    echo "市场数据:       data/logs/market_data_*.log"
    echo "信号日志:       data/logs/signals_*.log"
    echo ""
    
    # 6. 设置退出处理
    trap cleanup EXIT
    
    # 7. 保持脚本运行
    log_info "按Ctrl+C停止所有服务..."
    wait
}

# 清理函数
cleanup() {
    log_info "正在停止所有服务..."
    
    # 停止整合系统
    if [ ! -z "$INTEGRATED_PID" ]; then
        kill $INTEGRATED_PID 2>/dev/null || true
    fi
    
    # 停止OpenClaw
    if [ ! -z "$OPENCLAW_PID" ]; then
        kill $OPENCLAW_PID 2>/dev/null || true
    fi
    
    # 停止交易引擎
    if [ ! -z "$TRADING_PID" ]; then
        kill $TRADING_PID 2>/dev/null || true
    fi
    
    # 停止Redis
    docker stop polymarket-redis 2>/dev/null || true
    docker rm polymarket-redis 2>/dev/null || true
    
    log_success "所有服务已停止"
}

# 运行主函数
main "$@"