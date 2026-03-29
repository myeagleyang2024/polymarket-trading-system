# Polymarket整合交易系统Makefile

.PHONY: help install build test start stop clean monitor logs

# 默认目标
help:
	@echo "Polymarket整合交易系统管理命令"
	@echo ""
	@echo "可用命令:"
	@echo "  make install    安装所有依赖"
	@echo "  make build      构建所有组件"
	@echo "  make test       运行测试"
	@echo "  make start      启动所有服务"
	@echo "  make stop       停止所有服务"
	@echo "  make restart    重启所有服务"
	@echo "  make status     查看服务状态"
	@echo "  make monitor    监控系统状态"
	@echo "  make logs       查看日志"
	@echo "  make clean      清理构建文件"
	@echo "  make demo       运行演示"
	@echo "  make backup     备份数据"
	@echo ""

# 安装依赖
install:
	@echo "安装系统依赖..."
	
	# 检查Docker
	@if ! command -v docker &> /dev/null; then \
		echo "请先安装Docker: https://docs.docker.com/get-docker/"; \
		exit 1; \
	fi
	
	# 检查Node.js
	@if ! command -v node &> /dev/null; then \
		echo "请先安装Node.js (>=18): https://nodejs.org/"; \
		exit 1; \
	fi
	
	# 检查Go
	@if ! command -v go &> /dev/null; then \
		echo "请先安装Go (>=1.21): https://golang.org/dl/"; \
		exit 1; \
	fi
	
	# 安装Node.js依赖
	@echo "安装Node.js依赖..."
	cd trading && npm install
	
	# 安装Go依赖
	@echo "安装Go依赖..."
	go mod download
	
	# 创建必要目录
	@echo "创建数据目录..."
	mkdir -p data/logs
	mkdir -p data/backtest
	mkdir -p data/config
	
	# 复制配置文件
	@if [ ! -f "configs/integrated.yaml" ]; then \
		echo "复制配置文件..."; \
		cp configs/integrated.yaml.example configs/integrated.yaml; \
	fi
	
	@if [ ! -f "trading/.env" ]; then \
		echo "复制交易环境变量..."; \
		cp trading/.env.example trading/.env; \
	fi
	
	@echo "安装完成！"

# 构建所有组件
build:
	@echo "构建所有组件..."
	
	# 构建整合系统
	@echo "构建整合系统..."
	cd cmd/integrated && go build -o ../../bin/polymarket-integrated
	
	# 构建Agent客户端
	@echo "构建Agent客户端..."
	cd internal/agents && go build ./...
	
	# 构建市场数据客户端
	@echo "构建市场数据客户端..."
	cd internal/market && go build ./...
	
	@echo "构建完成！"

# 运行测试
test:
	@echo "运行测试..."
	
	# Go测试
	@echo "运行Go测试..."
	go test ./... -v
	
	# Node.js测试
	@echo "运行Node.js测试..."
	cd trading && npm test
	
	@echo "测试完成！"

# 启动所有服务
start:
	@echo "启动所有服务..."
	@chmod +x scripts/start_all.sh
	@./scripts/start_all.sh

# 停止所有服务
stop:
	@echo "停止所有服务..."
	
	# 停止整合系统
	@if pgrep -f "polymarket-integrated" > /dev/null; then \
		echo "停止整合系统..."; \
		pkill -f "polymarket-integrated"; \
	fi
	
	# 停止OpenClaw
	@if pgrep -f "openclaw serve" > /dev/null; then \
		echo "停止OpenClaw..."; \
		pkill -f "openclaw serve"; \
	fi
	
	# 停止Node.js交易引擎
	@if pgrep -f "node index.js" > /dev/null; then \
		echo "停止交易引擎..."; \
		pkill -f "node index.js"; \
	fi
	
	# 停止Redis
	@if docker ps | grep -q "polymarket-redis"; then \
		echo "停止Redis..."; \
		docker stop polymarket-redis; \
		docker rm polymarket-redis; \
	fi
	
	@echo "所有服务已停止"

# 重启所有服务
restart: stop start
	@echo "服务已重启"

# 查看服务状态
status:
	@echo "服务状态:"
	@echo "----------------------------------------"
	
	# 检查Redis
	@if docker ps | grep -q "polymarket-redis"; then \
		echo "Redis:         运行中"; \
	else \
		echo "Redis:         未运行"; \
	fi
	
	# 检查交易引擎
	@if pgrep -f "node index.js" > /dev/null; then \
		echo "交易引擎:      运行中 (端口:3000)"; \
	else \
		echo "交易引擎:      未运行"; \
	fi
	
	# 检查OpenClaw
	@if pgrep -f "openclaw serve" > /dev/null; then \
		echo "OpenClaw:      运行中 (端口:8080)"; \
	else \
		echo "OpenClaw:      未运行"; \
	fi
	
	# 检查整合系统
	@if pgrep -f "polymarket-integrated" > /dev/null; then \
		echo "整合系统:      运行中 (端口:8081)"; \
	else \
		echo "整合系统:      未运行"; \
	fi
	
	@echo "----------------------------------------"

# 监控系统状态
monitor:
	@echo "开始监控系统状态..."
	@echo "按Ctrl+C退出"
	@echo ""
	
	@while true; do \
		clear; \
		echo "系统监控 - $(date)"; \
		echo "========================================"; \
		echo ""; \
		\
		# 显示服务状态 \
		echo "服务状态:"; \
		echo "----------------------------------------"; \
		if docker ps | grep -q "polymarket-redis"; then \
			echo "Redis:         ✓"; \
		else \
			echo "Redis:         ✗"; \
		fi; \
		if curl -s http://localhost:3000/health > /dev/null; then \
			echo "交易引擎:      ✓"; \
		else \
			echo "交易引擎:      ✗"; \
		fi; \
		if curl -s http://localhost:8080/health > /dev/null 2>&1; then \
			echo "OpenClaw:      ✓"; \
		else \
			echo "OpenClaw:      ✗"; \
		fi; \
		if curl -s http://localhost:8081/health > /dev/null; then \
			echo "整合系统:      ✓"; \
		else \
			echo "整合系统:      ✗"; \
		fi; \
		echo ""; \
		\
		# 显示系统指标 \
		echo "系统指标:"; \
		echo "----------------------------------------"; \
		if [ -f "data/logs/trading_$(date +%Y%m%d).log" ]; then \
			echo "今日日志:      $(wc -l < data/logs/trading_$(date +%Y%m%d).log) 行"; \
		else \
			echo "今日日志:      0 行"; \
		fi; \
		echo "内存使用:      $(free -m | awk 'NR==2{printf "%.1f%%", $3*100/$2}')"; \
		echo "CPU使用:       $(top -bn1 | grep "Cpu(s)" | awk '{print $2}')%"; \
		echo ""; \
		\
		# 显示交易统计 \
		echo "交易统计:"; \
		echo "----------------------------------------"; \
		if curl -s http://localhost:8081/api/v1/status > /dev/null; then \
			STATUS=$$(curl -s http://localhost:8081/api/v1/status); \
			echo "市场数量:      $$(echo $$STATUS | jq '.markets | length' 2>/dev/null || echo "0")"; \
			echo "活跃交易:      $$(echo $$STATUS | jq '.trades | length' 2>/dev/null || echo "0")"; \
			echo "总交易数:      $$(echo $$STATUS | jq '.system.trades_executed' 2>/dev/null || echo "0")"; \
		else \
			echo "市场数量:      0"; \
			echo "活跃交易:      0"; \
			echo "总交易数:      0"; \
		fi; \
		echo ""; \
		\
		sleep 5; \
	done

# 查看日志
logs:
	@echo "选择要查看的日志:"
	@echo "1. 整合系统日志"
	@echo "2. 交易引擎日志"
	@echo "3. 市场数据日志"
	@echo "4. 信号日志"
	@echo "5. 错误日志"
	@echo "6. 所有日志"
	@read -p "请输入选项 (1-6): " choice; \
	case $$choice in \
		1) \
			tail -f data/logs/trading_$(date +%Y%m%d).log \
			;; \
		2) \
			cd trading && tail -f logs/combined.log \
			;; \
		3) \
			tail -f data/logs/market_data_$(date +%Y%m%d).log \
			;; \
		4) \
			tail -f data/logs/signals_$(date +%Y%m%d).log \
			;; \
		5) \
			tail -f data/logs/errors_$(date +%Y%m%d).log \
			;; \
		6) \
			multitail -s 2 \
				-l "tail -f data/logs/trading_$(date +%Y%m%d).log" \
				-l "tail -f data/logs/market_data_$(date +%Y%m%d).log" \
				-l "tail -f data/logs/signals_$(date +%Y%m%d).log" \
			;; \
		*) \
			echo "无效选项" \
			;; \
	esac

# 运行演示
demo:
	@echo "运行演示..."
	
	# 确保服务运行
	@if ! curl -s http://localhost:3000/health > /dev/null; then \
		echo "请先启动交易引擎: make start"; \
		exit 1; \
	fi
	
	@if ! curl -s http://localhost:8081/health > /dev/null; then \
		echo "请先启动整合系统: make start"; \
		exit 1; \
	fi
	
	# 运行演示脚本
	@echo "启动演示..."
	cd trading && node examples/demo.js

# 备份数据
backup:
	@echo "备份数据..."
	
	# 创建备份目录
	BACKUP_DIR="backup/$(date +%Y%m%d_%H%M%S)"
	mkdir -p $$BACKUP_DIR
	
	# 备份配置文件
	@echo "备份配置文件..."
	cp -r configs $$BACKUP_DIR/
	cp trading/.env $$BACKUP_DIR/ 2>/dev/null || true
	
	# 备份数据
	@echo "备份数据文件..."
	cp -r data $$BACKUP_DIR/ 2>/dev/null || true
	
	# 备份日志
	@echo "备份日志文件..."
	find data/logs -name "*.log" -exec cp {} $$BACKUP_DIR/logs/ \; 2>/dev/null || true
	
	# 创建压缩包
	@echo "创建压缩包..."
	tar -czf $$BACKUP_DIR.tar.gz $$BACKUP_DIR
	rm -rf $$BACKUP_DIR
	
	@echo "备份完成: $$BACKUP_DIR.tar.gz"

# 清理构建文件
clean:
	@echo "清理构建文件..."
	
	# 清理Go构建文件
	rm -rf bin/
	rm -rf cmd/integrated/polymarket-integrated
	
	# 清理Node.js构建文件
	cd trading && rm -rf node_modules/
	
	# 清理数据文件（保留日志）
	@echo "是否清理数据文件？ (y/N)"
	@read choice; \
	if [ "$$choice" = "y" ] || [ "$$choice" = "Y" ]; then \
		rm -rf data/backtest/*; \
		echo "数据文件已清理"; \
	else \
		echo "保留数据文件"; \
	fi
	
	@echo "清理完成！"

# Docker相关命令
docker-build:
	@echo "构建Docker镜像..."
	docker build -t polymarket-trading -f docker/Dockerfile.integrated .

docker-run:
	@echo "运行Docker容器..."
	docker run -d \
		--name polymarket-trading \
		-p 3000:3000 \
		-p 8080:8080 \
		-p 8081:8081 \
		-p 6379:6379 \
		-v $(PWD)/data:/app/data \
		polymarket-trading

docker-stop:
	@echo "停止Docker容器..."
	docker stop polymarket-trading
	docker rm polymarket-trading

# 开发命令
dev:
	@echo "启动开发环境..."
	
	# 启动Redis
	@if ! docker ps | grep -q "polymarket-redis"; then \
		docker run -d --name polymarket-redis-dev \
			-p 6379:6379 \
			redis:alpine; \
	fi
	
	# 启动交易引擎（开发模式）
	cd trading && npm run dev &
	
	# 启动整合系统（开发模式）
	cd cmd/integrated && go run main.go &
	
	@echo "开发环境已启动"
	@echo "交易引擎: http://localhost:3000"
	@echo "整合系统: http://localhost:8081"

# 性能测试
benchmark:
	@echo "运行性能测试..."
	
	# 启动测试环境
	@echo "启动测试环境..."
	make start
	
	# 等待服务启动
	sleep 10
	
	# 运行负载测试
	@echo "运行负载测试..."
	cd scripts && ./load_test.sh
	
	# 生成报告
	@echo "生成性能报告..."
	cd scripts && ./generate_report.sh
	
	@echo "性能测试完成！"