package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// DBPoolStats representa o snapshot de estatísticas do pool PostgreSQL (pgxpool).
type DBPoolStats struct {
	AcquiredConns int32
	IdleConns     int32
	TotalConns    int32
	MaxConns      int32
	AcquireCount  int64
}

// Registry encapsula um registro Prometheus isolado (sem estado global mutável)
// com métricas HTTP, runtime Go, pool PostgreSQL, SSE e eventos de domínio.
type Registry struct {
	reg *prometheus.Registry

	httpRequestsTotal   *prometheus.CounterVec
	httpRequestDuration *prometheus.HistogramVec
	httpInFlight        prometheus.Gauge

	ordersCreatedTotal       *prometheus.CounterVec
	orderStatusUpdatesTotal  *prometheus.CounterVec
	reservationsExpiredTotal prometheus.Counter
	stockLowAlertsTotal      *prometheus.CounterVec
	pixWebhooksTotal         *prometheus.CounterVec
}

// NewRegistry cria um novo registro Prometheus com coletores Go/processo e métricas da aplicação.
func NewRegistry() *Registry {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	r := &Registry{
		reg: reg,
		httpRequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "artisan",
				Subsystem: "http",
				Name:      "requests_total",
				Help:      "Total de requisições HTTP processadas por método, rota e código de status.",
			},
			[]string{"method", "route", "status_code"},
		),
		httpRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "artisan",
				Subsystem: "http",
				Name:      "request_duration_seconds",
				Help:      "Latência das requisições HTTP em segundos por método e rota.",
				Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
			},
			[]string{"method", "route"},
		),
		httpInFlight: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Namespace: "artisan",
				Subsystem: "http",
				Name:      "in_flight_requests",
				Help:      "Número atual de requisições HTTP em andamento.",
			},
		),
		ordersCreatedTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "artisan",
				Subsystem: "orders",
				Name:      "created_total",
				Help:      "Total de pedidos criados por origem (web, balcao, whatsapp, telefone).",
			},
			[]string{"origin"},
		),
		orderStatusUpdatesTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "artisan",
				Subsystem: "orders",
				Name:      "status_updates_total",
				Help:      "Total de atualizações de status de pedidos publicadas por status de destino.",
			},
			[]string{"status"},
		),
		reservationsExpiredTotal: prometheus.NewCounter(
			prometheus.CounterOpts{
				Namespace: "artisan",
				Subsystem: "reservations",
				Name:      "expired_total",
				Help:      "Total de reservas Pix expiradas e canceladas automaticamente pelo worker.",
			},
		),
		stockLowAlertsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "artisan",
				Subsystem: "stock",
				Name:      "low_alerts_total",
				Help:      "Total de alertas de estoque baixo emitidos por tipo de alvo.",
			},
			[]string{"target_type"},
		),
		pixWebhooksTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "artisan",
				Subsystem: "pix",
				Name:      "webhooks_total",
				Help:      "Total de notificações webhook Pix recebidas por resultado (ok, error).",
			},
			[]string{"result"},
		),
	}

	reg.MustRegister(
		r.httpRequestsTotal,
		r.httpRequestDuration,
		r.httpInFlight,
		r.ordersCreatedTotal,
		r.orderStatusUpdatesTotal,
		r.reservationsExpiredTotal,
		r.stockLowAlertsTotal,
		r.pixWebhooksTotal,
	)

	return r
}

// Handler retorna o http.Handler Prometheus vinculado ao registro isolado.
func (r *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(r.reg, promhttp.HandlerOpts{})
}

// IncHTTPInFlight incrementa o gauge de requisições HTTP em andamento.
func (r *Registry) IncHTTPInFlight() {
	if r == nil {
		return
	}
	r.httpInFlight.Inc()
}

// DecHTTPInFlight decrementa o gauge de requisições HTTP em andamento.
func (r *Registry) DecHTTPInFlight() {
	if r == nil {
		return
	}
	r.httpInFlight.Dec()
}

// ObserveHTTPRequest registra contagem e duração de uma requisição HTTP concluída.
func (r *Registry) ObserveHTTPRequest(method, route string, statusCode int, duration time.Duration) {
	if r == nil {
		return
	}
	if route == "" {
		route = "unmatched"
	}
	code := strconv.Itoa(statusCode)
	r.httpRequestsTotal.WithLabelValues(method, route, code).Inc()
	r.httpRequestDuration.WithLabelValues(method, route).Observe(duration.Seconds())
}

// IncOrderCreated registra a criação de um pedido pela origem informada.
func (r *Registry) IncOrderCreated(origin string) {
	if r == nil {
		return
	}
	if origin == "" {
		origin = "unknown"
	}
	r.ordersCreatedTotal.WithLabelValues(origin).Inc()
}

// IncOrderStatusUpdated registra uma transição/atualização de status de pedido.
func (r *Registry) IncOrderStatusUpdated(status string) {
	if r == nil {
		return
	}
	if status == "" {
		status = "unknown"
	}
	r.orderStatusUpdatesTotal.WithLabelValues(status).Inc()
}

// IncReservationExpired registra uma reserva Pix expirada automaticamente.
func (r *Registry) IncReservationExpired() {
	if r == nil {
		return
	}
	r.reservationsExpiredTotal.Inc()
}

// IncStockLowAlert registra um alerta de estoque mínimo atingido.
func (r *Registry) IncStockLowAlert(targetType string) {
	if r == nil {
		return
	}
	if targetType == "" {
		targetType = "unknown"
	}
	r.stockLowAlertsTotal.WithLabelValues(targetType).Inc()
}

// IncPixWebhook registra o resultado do processamento de um webhook Pix.
func (r *Registry) IncPixWebhook(result string) {
	if r == nil {
		return
	}
	if result == "" {
		result = "unknown"
	}
	r.pixWebhooksTotal.WithLabelValues(result).Inc()
}

// RegisterDBPool registra um coletor sob demanda para métricas do pool PostgreSQL.
func (r *Registry) RegisterDBPool(statsFn func() DBPoolStats) {
	if r == nil || statsFn == nil {
		return
	}
	r.reg.MustRegister(&dbPoolCollector{
		statsFn: statsFn,
		acquiredDesc: prometheus.NewDesc(
			"artisan_db_pool_acquired_conns",
			"Número atual de conexões adquiridas no pool PostgreSQL.",
			nil, nil,
		),
		idleDesc: prometheus.NewDesc(
			"artisan_db_pool_idle_conns",
			"Número atual de conexões ociosas no pool PostgreSQL.",
			nil, nil,
		),
		totalDesc: prometheus.NewDesc(
			"artisan_db_pool_total_conns",
			"Número total atual de conexões abertas no pool PostgreSQL.",
			nil, nil,
		),
		maxDesc: prometheus.NewDesc(
			"artisan_db_pool_max_conns",
			"Limite máximo de conexões configurado no pool PostgreSQL.",
			nil, nil,
		),
		acquireCountDesc: prometheus.NewDesc(
			"artisan_db_pool_acquire_count_total",
			"Total acumulado de aquisições de conexão bem-sucedidas no pool PostgreSQL.",
			nil, nil,
		),
	})
}

// RegisterRealtimeStats registra métricas sob demanda do barramento SSE em tempo real.
func (r *Registry) RegisterRealtimeStats(subscribersFn func() int, droppedFn func() int64) {
	if r == nil {
		return
	}
	if subscribersFn != nil {
		r.reg.MustRegister(prometheus.NewGaugeFunc(
			prometheus.GaugeOpts{
				Namespace: "artisan",
				Subsystem: "sse",
				Name:      "active_subscribers",
				Help:      "Número atual de assinantes conectados ao stream SSE de pedidos.",
			},
			func() float64 { return float64(subscribersFn()) },
		))
	}
	if droppedFn != nil {
		r.reg.MustRegister(prometheus.NewCounterFunc(
			prometheus.CounterOpts{
				Namespace: "artisan",
				Subsystem: "sse",
				Name:      "events_dropped_total",
				Help:      "Total acumulado de eventos SSE descartados por buffer cheio.",
			},
			func() float64 { return float64(droppedFn()) },
		))
	}
}

type dbPoolCollector struct {
	statsFn          func() DBPoolStats
	acquiredDesc     *prometheus.Desc
	idleDesc         *prometheus.Desc
	totalDesc        *prometheus.Desc
	maxDesc          *prometheus.Desc
	acquireCountDesc *prometheus.Desc
}

func (c *dbPoolCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.acquiredDesc
	ch <- c.idleDesc
	ch <- c.totalDesc
	ch <- c.maxDesc
	ch <- c.acquireCountDesc
}

func (c *dbPoolCollector) Collect(ch chan<- prometheus.Metric) {
	st := c.statsFn()
	ch <- prometheus.MustNewConstMetric(c.acquiredDesc, prometheus.GaugeValue, float64(st.AcquiredConns))
	ch <- prometheus.MustNewConstMetric(c.idleDesc, prometheus.GaugeValue, float64(st.IdleConns))
	ch <- prometheus.MustNewConstMetric(c.totalDesc, prometheus.GaugeValue, float64(st.TotalConns))
	ch <- prometheus.MustNewConstMetric(c.maxDesc, prometheus.GaugeValue, float64(st.MaxConns))
	ch <- prometheus.MustNewConstMetric(c.acquireCountDesc, prometheus.CounterValue, float64(st.AcquireCount))
}
