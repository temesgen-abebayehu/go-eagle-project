package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"practice/internal/config"
	databaseModel "practice/internal/constant/model/db"
	"practice/internal/handler"
	"practice/internal/infrastructure"
	"practice/internal/repository"
	"practice/internal/security"
	"practice/internal/service"
	"practice/platform/workerpool"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	appConfig, err := config.Load()
	if err != nil {
		logger.Fatalf("invalid configuration: %v", err)
	}

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()
	postgresPool, err := infrastructure.NewPostgresPool(startupCtx, appConfig.PostgresURL)
	if err != nil {
		logger.Fatalf("connect PostgreSQL: %v", err)
	}
	defer postgresPool.Close()
	if err := postgresPool.Ping(startupCtx); err != nil {
		logger.Fatalf("ping PostgreSQL: %v", err)
	}

	redisClient := infrastructure.NewRedisClient(appConfig.RedisAddr, appConfig.RedisPassword, appConfig.RedisDB)
	if err := redisClient.Ping(startupCtx).Err(); err != nil {
		logger.Fatalf("ping Redis: %v", err)
	}
	defer redisClient.Close()

	sqlQueries := databaseModel.New(postgresPool)

	userRepository := repository.NewUserRepository(sqlQueries)
	refreshSessionRepository := repository.NewRefreshSessionRepository(postgresPool, sqlQueries)
	categoryRepository := repository.NewCategoryRepository(sqlQueries)
	transactionRepository := repository.NewTransactionRepository(sqlQueries)
	analyticsRepository := repository.NewAnalyticsRepository(sqlQueries)
	reportRepository := repository.NewReportRepository(sqlQueries)
	redisSessionStore := repository.NewRedisSessionStore(redisClient)

	userService := service.NewUserService(userRepository, redisSessionStore)
	categoryService := service.NewCategoryService(categoryRepository)
	transactionService := service.NewTransactionService(transactionRepository, categoryRepository)
	analyticsService := service.NewAnalyticsService(analyticsRepository)

	tokenManager := security.NewTokenManager(appConfig.JWTSecret, appConfig.JWTIssuer, appConfig.JWTExpiration)
	authService := service.NewAuthService(
		userRepository,
		redisSessionStore,
		refreshSessionRepository,
		security.NewPasswordHasher(0),
		tokenManager,
		appConfig.SessionTTL,
	)

	reportWorkerPool := workerpool.New(4, 100, logger)
	reportWorkerPool.Start()
	reportService := service.NewReportService(reportRepository, analyticsService, reportWorkerPool, 30*time.Second, logger)
	requestHandler := handler.NewHandler(userService, authService, categoryService, transactionService, analyticsService, reportService, tokenManager, redisSessionStore, logger)

	httpServer := &http.Server{Handler: requestHandler.Routes()}

	httpListener, err := net.Listen("tcp", appConfig.HTTPAddr)
	if err != nil {
		logger.Fatalf("cannot listen on %s: %v", appConfig.HTTPAddr, err)
	}
	logger.Printf("server listening on http://localhost%s", appConfig.HTTPAddr)

	shutdownSignalContext, stopSignalNotifications := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignalNotifications()

	go func() {
		if err := httpServer.Serve(httpListener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("server error: %v", err)
		}
	}()

	<-shutdownSignalContext.Done()
	logger.Println("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Printf("forced shutdown: %v", err)
	}
	if err := reportWorkerPool.Stop(shutdownCtx); err != nil {
		logger.Printf("report worker shutdown: %v", err)
	}
	logger.Println("server stopped")
}
