.PHONY: up down logs clean restart

# 启动所有服务
up:
	docker-compose up -d
	@echo "✅ 服务已启动"
	@echo "📊 Grafana: http://localhost:3000 (admin/admin)"
	@echo "🔍 Prometheus: http://localhost:9090"
	@echo "🚀 Golang App: http://localhost:8080"

# 停止所有服务
down:
	docker-compose down
	@echo "✅ 服务已停止"

# 查看日志
logs:
	docker-compose logs -f

# 查看 Prometheus 日志
logs-prometheus:
	docker-compose logs -f prometheus

# 查看 Grafana 日志
logs-grafana:
	docker-compose logs -f grafana

# 查看 Golang 应用日志
logs-app:
	docker-compose logs -f golang-app

# 重启所有服务
restart:
	docker-compose restart
	@echo "✅ 服务已重启"

# 重新构建并启动
rebuild:
	docker-compose up -d --build
	@echo "✅ 服务已重新构建并启动"

# 清理数据（谨慎使用）
clean:
	docker-compose down -v
	@echo "⚠️  所有数据已清理"

# 查看服务状态
status:
	docker-compose ps

# 进入 Prometheus 容器
shell-prometheus:
	docker-compose exec prometheus sh

# 进入 Grafana 容器
shell-grafana:
	docker-compose exec grafana sh

# 进入 Golang 应用容器
shell-app:
	docker-compose exec golang-app sh

# 生成测试流量
test-traffic:
	@echo "生成测试流量..."
	@for i in $$(seq 1 100); do \
		curl -s http://localhost:8080/api/users > /dev/null; \
		sleep 0.1; \
	done
	@echo "✅ 测试流量生成完成"

# 检查服务健康状态
health:
	@echo "检查服务健康状态..."
	@curl -f http://localhost:9090/-/healthy && echo "✅ Prometheus 健康" || echo "❌ Prometheus 不健康"
	@curl -f http://localhost:3000/api/health && echo "✅ Grafana 健康" || echo "❌ Grafana 不健康"
	@curl -f http://localhost:8080/health && echo "✅ Golang App 健康" || echo "❌ Golang App 不健康"

# 备份 Grafana 数据
backup-grafana:
	docker run --rm -v promdemo_grafana_data:/data -v $$(pwd):/backup alpine tar czf /backup/grafana-backup-$$(date +%Y%m%d-%H%M%S).tar.gz /data
	@echo "✅ Grafana 数据已备份"

# 帮助信息
help:
	@echo "可用命令:"
	@echo "  make up              - 启动所有服务"
	@echo "  make down            - 停止所有服务"
	@echo "  make logs            - 查看所有日志"
	@echo "  make logs-prometheus - 查看 Prometheus 日志"
	@echo "  make logs-grafana    - 查看 Grafana 日志"
	@echo "  make logs-app        - 查看 Golang 应用日志"
	@echo "  make restart         - 重启所有服务"
	@echo "  make rebuild         - 重新构建并启动"
	@echo "  make clean           - 清理所有数据（谨慎使用）"
	@echo "  make status          - 查看服务状态"
	@echo "  make test-traffic    - 生成测试流量"
	@echo "  make health          - 检查服务健康状态"
	@echo "  make backup-grafana  - 备份 Grafana 数据"
