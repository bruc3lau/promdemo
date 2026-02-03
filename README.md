# Prometheus & Grafana 监控系统

生产级别的 Prometheus 和 Grafana 监控系统，用于采集和可视化 Golang 后端服务状态。

## 🚀 快速启动

### 前置要求
- Docker
- Docker Compose

### 启动所有服务

```bash
# 使用 Docker Compose 启动
docker-compose up -d

# 或使用 Makefile
make up
```

### 访问服务

- **Grafana**: http://localhost:3000
  - 用户名: `admin`
  - 密码: `admin`
  - 首次登录后可以修改密码

- **Prometheus**: http://localhost:9090
  - 查看 Targets: http://localhost:9090/targets
  - 查看告警规则: http://localhost:9090/alerts

- **示例 Golang 服务**: http://localhost:8080
  - 健康检查: http://localhost:8080/health
  - Metrics: http://localhost:8080/metrics
  - API 端点:
    - http://localhost:8080/api/users
    - http://localhost:8080/api/orders
    - http://localhost:8080/api/tasks

## 📊 监控看板

系统自动配置了一个完整的 Golang 服务监控看板，包含以下面板：

1. **请求速率 (QPS)**: 实时请求量统计
2. **服务状态**: 服务健康状态
3. **错误率**: 4xx 和 5xx 错误率
4. **响应时间**: P50、P95、P99 延迟统计
5. **Goroutine 数量**: 并发协程监控
6. **内存使用**: 堆内存、系统内存使用情况
7. **GC 统计**: 垃圾回收频率和耗时

## 🔧 自定义配置

### 添加新的 Golang 服务监控

1. 在你的 Golang 服务中集成 Prometheus 客户端：

```go
import (
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
    // 暴露 metrics 端点
    http.Handle("/metrics", promhttp.Handler())
    http.ListenAndServe(":8080", nil)
}
```

2. 在 `prometheus/prometheus.yml` 中添加新的抓取目标：

```yaml
scrape_configs:
  - job_name: 'my-new-service'
    static_configs:
      - targets: ['my-service:8080']
        labels:
          service: 'my-service'
```

3. 重启 Prometheus：

```bash
docker-compose restart prometheus
```

### 自定义告警规则

编辑 `prometheus/alerts.yml` 文件，添加你的告警规则：

```yaml
groups:
  - name: my_alerts
    rules:
      - alert: MyCustomAlert
        expr: my_metric > 100
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "自定义告警"
          description: "指标超过阈值"
```

### 修改 Grafana 看板

1. 登录 Grafana (http://localhost:3000)
2. 进入 "Golang Service Monitoring" 看板
3. 点击右上角的设置图标进行编辑
4. 保存修改后，可以导出 JSON 并替换 `grafana/dashboards/golang-service.json`

## 📁 项目结构

```
promdemo/
├── docker-compose.yml          # Docker Compose 配置
├── prometheus/
│   ├── prometheus.yml          # Prometheus 主配置
│   └── alerts.yml              # 告警规则
├── grafana/
│   ├── provisioning/
│   │   ├── datasources/        # 数据源自动配置
│   │   └── dashboards/         # 看板自动加载配置
│   └── dashboards/
│       └── golang-service.json # Golang 服务监控看板
├── app/
│   ├── main.go                 # 示例 Golang 服务
│   ├── go.mod                  # Go 依赖
│   └── Dockerfile              # 应用 Docker 镜像
├── Makefile                    # 便捷操作命令
└── README.md                   # 本文档
```

## 🛠️ 常用命令

```bash
# 启动所有服务
make up

# 停止所有服务
make down

# 查看日志
make logs

# 查看特定服务日志
docker-compose logs -f prometheus
docker-compose logs -f grafana
docker-compose logs -f golang-app

# 重启服务
docker-compose restart prometheus
docker-compose restart grafana

# 清理数据（谨慎使用）
make clean
```

## 🧪 测试监控

生成一些测试流量来验证监控系统：

```bash
# 生成正常请求
for i in {1..100}; do
  curl http://localhost:8080/api/users
  sleep 0.1
done

# 生成订单请求
for i in {1..50}; do
  curl http://localhost:8080/api/orders
  sleep 0.2
done

# 触发任务处理
for i in {1..30}; do
  curl http://localhost:8080/api/tasks
  sleep 0.3
done
```

然后在 Grafana 看板中观察指标变化。

## 📈 生产环境建议

1. **数据持久化**: 默认配置已启用数据卷持久化，确保重启后数据不丢失

2. **告警通知**: 配置 Alertmanager 接收告警并发送通知（邮件、Slack、钉钉等）

3. **安全性**:
   - 修改 Grafana 默认密码
   - 使用反向代理（Nginx）添加 HTTPS
   - 限制 Prometheus 和 Grafana 的访问权限

4. **性能优化**:
   - 根据数据量调整 Prometheus 的 `storage.tsdb.retention.time`
   - 调整抓取间隔 `scrape_interval` 以平衡精度和性能

5. **高可用**:
   - 部署多个 Prometheus 实例
   - 使用 Thanos 或 Cortex 实现长期存储和查询

## ❓ 常见问题

### Q: Grafana 看板没有数据？
A: 检查以下几点：
1. Prometheus 是否正常运行：访问 http://localhost:9090/targets
2. Golang 服务是否正常暴露 metrics：访问 http://localhost:8080/metrics
3. 确保服务之间网络互通

### Q: 如何添加更多监控指标？
A: 在 Golang 代码中使用 Prometheus 客户端库创建自定义指标：

```go
import "github.com/prometheus/client_golang/prometheus/promauto"

var myCounter = promauto.NewCounter(prometheus.CounterOpts{
    Name: "my_custom_metric_total",
    Help: "My custom metric description",
})

// 使用
myCounter.Inc()
```

### Q: 如何备份 Grafana 配置？
A: Grafana 数据存储在 Docker 卷中，可以使用以下命令备份：

```bash
docker run --rm -v promdemo_grafana_data:/data -v $(pwd):/backup alpine tar czf /backup/grafana-backup.tar.gz /data
```

## 📚 参考资料

- [Prometheus 官方文档](https://prometheus.io/docs/)
- [Grafana 官方文档](https://grafana.com/docs/)
- [Prometheus Go 客户端](https://github.com/prometheus/client_golang)
- [PromQL 查询语言](https://prometheus.io/docs/prometheus/latest/querying/basics/)

## 📝 License

MIT
