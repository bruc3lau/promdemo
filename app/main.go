package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTP 请求总数
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// HTTP 请求持续时间
	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// 业务指标示例：活跃用户数
	activeUsers = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_users",
			Help: "Number of active users",
		},
	)

	// 业务指标示例：处理的任务数
	tasksProcessed = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "tasks_processed_total",
			Help: "Total number of tasks processed",
		},
	)
)

// metricsMiddleware 是一个 HTTP 中间件，用于自动记录请求指标
func metricsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 创建一个响应写入器包装器来捕获状态码
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// 调用实际的处理函数
		next(wrapped, r)

		// 记录指标
		duration := time.Since(start).Seconds()
		httpRequestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
		httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, fmt.Sprintf("%d", wrapped.statusCode)).Inc()
	}
}

// responseWriter 包装器用于捕获状态码
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// 健康检查端点
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// 模拟用户列表接口
func usersHandler(w http.ResponseWriter, r *http.Request) {
	// 模拟一些延迟
	delay := time.Duration(rand.Intn(100)) * time.Millisecond
	time.Sleep(delay)

	// 10% 的概率返回错误
	if rand.Float32() < 0.1 {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "internal server error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"users": ["Alice", "Bob", "Charlie"]}`))
}

// 模拟订单接口
func ordersHandler(w http.ResponseWriter, r *http.Request) {
	// 模拟一些延迟
	delay := time.Duration(rand.Intn(200)) * time.Millisecond
	time.Sleep(delay)

	// 5% 的概率返回 404
	if rand.Float32() < 0.05 {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "order not found"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"orders": [{"id": 1, "amount": 100}, {"id": 2, "amount": 200}]}`))
}

// 模拟任务处理
func processTaskHandler(w http.ResponseWriter, r *http.Request) {
	// 模拟任务处理
	time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)

	// 增加任务计数
	tasksProcessed.Inc()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "task processed"}`))
}

// 后台任务：模拟活跃用户数变化
func simulateActiveUsers() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// 模拟活跃用户数在 100-1000 之间波动
		users := float64(100 + rand.Intn(900))
		activeUsers.Set(users)
	}
}

func main() {
	// 启动后台任务
	go simulateActiveUsers()

	// 注册路由
	http.HandleFunc("/health", metricsMiddleware(healthHandler))
	http.HandleFunc("/api/users", metricsMiddleware(usersHandler))
	http.HandleFunc("/api/orders", metricsMiddleware(ordersHandler))
	http.HandleFunc("/api/tasks", metricsMiddleware(processTaskHandler))

	// Prometheus metrics 端点
	http.Handle("/metrics", promhttp.Handler())

	// 启动服务器
	port := ":8080"
	log.Printf("Server starting on port %s", port)
	log.Printf("Metrics available at http://localhost%s/metrics", port)
	log.Printf("Health check at http://localhost%s/health", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
