package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mephi_go_hw/internal/config"
	"mephi_go_hw/internal/handlers"
	"mephi_go_hw/internal/middleware"
	"mephi_go_hw/internal/repositories"
	"mephi_go_hw/internal/router"
	"mephi_go_hw/internal/services"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func main() {
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	logrus.SetLevel(logrus.InfoLevel)

	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("Failed to load config: %v", err)
	}

	centralBankRate, err := services.GetCentralBankRate()
	if err != nil {
		logrus.Warnf("Не удалось получить ставку ЦБ РФ, используется %.2f%%: %v", cfg.CentralBank.BaseRate, err)
		centralBankRate = cfg.CentralBank.BaseRate
	} else {
		logrus.Infof("Ставка ЦБ РФ: %.2f%%", centralBankRate)
	}

	db, err := sql.Open("postgres", buildDBConnectionString(cfg))
	if err != nil {
		logrus.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logrus.Fatalf("Failed to ping database: %v", err)
	}
	logrus.Info("Подключение к базе данных установлено")

	userRepo := repositories.NewUserRepository(db)
	accountRepo := repositories.NewAccountRepository(db)
	cardRepo := repositories.NewCardRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)
	creditRepo := repositories.NewCreditRepository(db)

	userService := services.NewUserService(userRepo, cfg.JWT.Secret)
	accountService := services.NewAccountService(accountRepo)
	cardService := services.NewCardService(cardRepo, cfg.Card.SecretKey)
	transactionService := services.NewTransactionService(accountRepo, transactionRepo)
	emailService := services.NewEmailService(cfg.Email.Host, cfg.Email.Port, cfg.Email.User, cfg.Email.Password)
	creditService := services.NewCreditService(creditRepo, accountRepo, userRepo, emailService, centralBankRate)
	analyticsService := services.NewAnalyticsService(transactionRepo, creditRepo)

	authHandler := handlers.NewAuthHandler(userService)
	accountHandler := handlers.NewAccountHandler(accountService)
	cardHandler := handlers.NewCardHandler(cardService, accountService)
	transactionHandler := handlers.NewTransactionHandler(transactionService, accountService)
	creditHandler := handlers.NewCreditHandler(creditService)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)

	r := router.NewRouter(
		cfg.JWT.Secret,
		authHandler,
		accountHandler,
		cardHandler,
		transactionHandler,
		creditHandler,
		analyticsHandler,
	)
	r.Use(middleware.LoggingMiddleware)

	// Шедулер: проверка просроченных платежей каждые 12 часов
	ticker := time.NewTicker(12 * time.Hour)
	go func() {
		for range ticker.C {
			logrus.Info("Шедулер: проверка просроченных платежей...")
			if err := creditService.CheckOverduePayments(); err != nil {
				logrus.Errorf("Ошибка шедулера: %v", err)
			}
		}
	}()

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logrus.Infof("Сервер запущен на порту %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-done
	ticker.Stop()
	logrus.Info("Сервер останавливается...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server shutdown failed: %v", err)
	}

	logrus.Info("Сервер остановлен")
}

func buildDBConnectionString(cfg *config.Config) string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DB.Host, cfg.DB.Port, cfg.DB.User, cfg.DB.Password, cfg.DB.Name)
}
