package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/joao-accioly/artisan-store/api/internal/config"
	"github.com/joao-accioly/artisan-store/api/internal/domain"
	apphttp "github.com/joao-accioly/artisan-store/api/internal/http"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
	"github.com/joao-accioly/artisan-store/api/internal/platform/db"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/platform/metrics"
	"github.com/joao-accioly/artisan-store/api/internal/platform/storage"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
	"github.com/joao-accioly/artisan-store/api/internal/security"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "executa verificação de saúde local (/healthz) e encerra")
	flag.Parse()

	if *healthcheck {
		if err := runHealthcheck(); err != nil {
			slog.Error("healthcheck failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
		return
	}

	if err := run(); err != nil {
		slog.Error("application terminated with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func runHealthcheck() error {
	port := "8080"
	if rawPort := strings.TrimSpace(os.Getenv("API_PORT")); rawPort != "" {
		if parsed, err := strconv.Atoi(rawPort); err == nil && parsed > 0 && parsed <= 65535 {
			port = strconv.Itoa(parsed)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return checkHealthEndpoint(ctx, "http://127.0.0.1:"+port+"/healthz")
}

func checkHealthEndpoint(ctx context.Context, targetURL string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return fmt.Errorf("create healthcheck request: %w", err)
	}

	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("execute healthcheck request: %w", err)
	}
	closeErr := resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck returned HTTP %d", resp.StatusCode)
	}
	if closeErr != nil {
		return fmt.Errorf("close healthcheck response body: %w", closeErr)
	}
	return nil
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.AppEnv, cfg.LogLevel)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		if migErr := db.MigrateUp(ctx, pool); migErr != nil {
			return migErr
		}
		log.Info("database migrations applied successfully")
	}

	hasher := security.NewArgon2idHasher(security.DefaultArgon2idParams())

	if seedErr := db.SeedAdmin(ctx, pool, cfg, hasher, log); seedErr != nil {
		return seedErr
	}

	jwtManager, err := security.NewJWTManager(cfg.JWTAccessSecret, cfg.JWTAccessTTL)
	if err != nil {
		return err
	}

	imgStorage, uploadHandler, err := initStorage(ctx, cfg)
	if err != nil {
		return err
	}

	authService, err := service.NewAuthService(pool, hasher, jwtManager, cfg.JWTRefreshTTL, log)
	if err != nil {
		return err
	}
	userService := service.NewUserService(pool, hasher)
	catalogService, err := service.NewCatalogService(pool, imgStorage, cfg.StorageMaxUploadBytes, log)
	if err != nil {
		return err
	}
	inventoryService, err := service.NewInventoryService(pool, log)
	if err != nil {
		return err
	}

	metricsReg := metrics.NewRegistry()
	metricsReg.RegisterDBPool(func() metrics.DBPoolStats {
		st := pool.Stat()
		return metrics.DBPoolStats{
			AcquiredConns: st.AcquiredConns(),
			IdleConns:     st.IdleConns(),
			TotalConns:    st.TotalConns(),
			MaxConns:      st.MaxConns(),
			AcquireCount:  st.AcquireCount(),
		}
	})

	broker := realtime.NewInMemoryBroker(
		realtime.WithBufferSize(cfg.SSEClientBufferSize),
		realtime.WithLogger(log),
	)
	metricsReg.RegisterRealtimeStats(broker.SubscriberCount, broker.DroppedCount)
	orderPublisher := apphttp.NewOrderEventBridge(broker, log, metricsReg)

	paymentProvider, err := initPaymentProvider(cfg)
	if err != nil {
		return err
	}

	orderService, err := service.NewOrderService(
		pool,
		orderPublisher,
		service.OrderServiceConfig{
			DefaultPixReservationTTL: cfg.PixReservationTTL,
			PaymentProvider:          paymentProvider,
		},
		log,
	)
	if err != nil {
		return err
	}

	customerService, err := service.NewCustomerService(pool, log)
	if err != nil {
		return err
	}
	deliveryService, err := service.NewDeliveryService(pool, orderPublisher, log)
	if err != nil {
		return err
	}
	paymentService, err := service.NewPaymentService(pool, paymentProvider, orderPublisher, log)
	if err != nil {
		return err
	}
	reportService, err := service.NewReportService(pool, log)
	if err != nil {
		return err
	}

	reservationWorker, err := service.NewReservationWorker(
		pool,
		orderPublisher,
		service.ReservationWorkerConfig{Interval: cfg.ReservationExpirationInterval},
		log,
	)
	if err != nil {
		return err
	}

	workerCtx, cancelWorker := context.WithCancel(context.Background())
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		reservationWorker.Run(workerCtx)
	}()
	defer func() {
		cancelWorker()
		<-workerDone
		if closeErr := broker.Close(); closeErr != nil {
			log.Warn("failed to close realtime broker", slog.String("error", closeErr.Error()))
		}
	}()

	queries := sqlc.New(pool)
	userStatusChecker := func(ctx context.Context, userID uuid.UUID) (domain.Role, bool, error) {
		u, err := queries.GetUserByID(ctx, userID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", false, domain.NewUnauthorizedError("Usuário não encontrado")
			}
			return "", false, domain.NewInternalError("Erro ao verificar status do usuário", err)
		}
		return domain.Role(u.Role), u.Active, nil
	}

	var ready atomic.Bool
	ready.Store(true)

	router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{
		DB:                   pool,
		JWTManager:           jwtManager,
		UserStatusChecker:    userStatusChecker,
		Auth:                 authService,
		Users:                userService,
		Catalog:              catalogService,
		Inventory:            inventoryService,
		Orders:               orderService,
		Customers:            customerService,
		Deliveries:           deliveryService,
		Payments:             paymentService,
		Reports:              reportService,
		Realtime:             broker,
		SSEHeartbeatInterval: cfg.SSEHeartbeatInterval,
		MaxUploadBytes:       cfg.StorageMaxUploadBytes,
		UploadHandler:        uploadHandler,
		IsReady:              ready.Load,
		Metrics:              metricsReg,
	})

	srv := &http.Server{
		Addr:              cfg.Address(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening",
			slog.String("addr", srv.Addr),
			slog.String("env", cfg.AppEnv),
			slog.String("storage_driver", cfg.StorageDriver),
		)
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case serveErr := <-errCh:
		ready.Store(false)
		return serveErr
	case <-ctx.Done():
		ready.Store(false)
		log.Info("shutdown signal received, draining connections...")
	}

	// Encerra worker e fecha canais SSE antes de srv.Shutdown para não aguardar o shutdownTimeout.
	cancelWorker()
	<-workerDone
	if closeErr := broker.Close(); closeErr != nil {
		log.Warn("failed to close realtime broker", slog.String("error", closeErr.Error()))
	}

	shutdownTimeout := max(15*time.Second, cfg.WriteTimeout)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	log.Info("http server stopped gracefully")
	return nil
}

func initStorage(ctx context.Context, cfg *config.Config) (storage.Storage, http.Handler, error) {
	switch cfg.StorageDriver {
	case config.StorageDriverLocal:
		localStore, err := storage.NewLocalStorage(cfg.StorageLocalDir, cfg.StoragePublicURL)
		if err != nil {
			return nil, nil, fmt.Errorf("init local storage: %w", err)
		}
		return localStore, localStore.FileServerHandler("/uploads"), nil
	case config.StorageDriverS3:
		s3Store, err := storage.NewS3Storage(ctx, storage.S3Config{
			Endpoint:      cfg.StorageS3Endpoint,
			Region:        cfg.StorageS3Region,
			Bucket:        cfg.StorageS3Bucket,
			AccessKey:     cfg.StorageS3AccessKey,
			SecretKey:     cfg.StorageS3SecretKey,
			PublicBaseURL: cfg.StoragePublicURL,
			UsePathStyle:  cfg.StorageS3UsePathStyle,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("init s3 storage: %w", err)
		}
		return s3Store, nil, nil
	default:
		return nil, nil, fmt.Errorf("unsupported storage driver %q", cfg.StorageDriver)
	}
}

func initPaymentProvider(cfg *config.Config) (payment.Provider, error) {
	switch cfg.PaymentProvider {
	case config.PaymentProviderFake:
		return payment.NewFakeProvider(payment.FakeProviderConfig{
			WebhookSecret: cfg.PixWebhookSecret,
			PixKey:        cfg.PixKey,
			MerchantName:  cfg.PixMerchantName,
			MerchantCity:  cfg.PixMerchantCity,
		}), nil
	case config.PaymentProviderPix:
		return payment.NewPixHTTPProvider(payment.PixHTTPConfig{
			BaseURL:       cfg.PixGatewayBaseURL,
			APIKey:        cfg.PixGatewayAPIKey,
			WebhookSecret: cfg.PixWebhookSecret,
			PixKey:        cfg.PixKey,
			MerchantName:  cfg.PixMerchantName,
			MerchantCity:  cfg.PixMerchantCity,
			Timeout:       cfg.PixGatewayTimeout,
		})
	default:
		return nil, fmt.Errorf("unsupported payment provider %q", cfg.PaymentProvider)
	}
}
