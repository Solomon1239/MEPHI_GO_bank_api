package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq" // регистрирует драйвер postgres через init()
	"github.com/sirupsen/logrus"

	"bankapi/internal/config"
	"bankapi/internal/handler"
	"bankapi/internal/middleware"
	"bankapi/internal/repository"
	"bankapi/internal/router"
	"bankapi/internal/service"
	"bankapi/migrations"
)

func main() {
	log := logrus.New()
	log.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})

	cfg, err := config.Load()
	if err != nil {
		log.WithError(err).Fatal("ошибка конфигурации")
	}

	if level, lerr := logrus.ParseLevel(cfg.LogLevel); lerr == nil {
		log.SetLevel(level)
	} else {
		log.Warnf("неизвестный LOG_LEVEL=%q, остаюсь на info", cfg.LogLevel)
	}

	db, err := connectDB(cfg, log)
	if err != nil {
		log.WithError(err).Fatal("нет подключения к базе данных")
	}
	defer db.Close()

	if _, err := db.Exec(migrations.Schema); err != nil {
		log.WithError(err).Fatal("не удалось применить схему БД")
	}
	log.Info("схема БД готова")

	store := repository.New(db)

	cbr := service.NewCBRClient(log)
	email := service.NewEmailService(
		cfg.SMTPEnabled, cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPFrom, log,
	)

	authService := service.NewAuthService(store, cfg.JWTSecret, log)
	accountService := service.NewAccountService(store, log)
	cardService := service.NewCardService(store, cfg.PGPPassphrase, cfg.HMACSecret, log)
	creditService := service.NewCreditService(store, cbr, email, cfg.BankMargin, log)
	analyticsService := service.NewAnalyticsService(store, log)

	// контекст отменяем при выходе, тогда шедулер остановится вместе с сервером
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	service.NewScheduler(store, email, cfg.SchedulerInterval, log).Start(ctx)

	h := handler.New(authService, accountService, cardService, creditService, analyticsService, cbr, log)
	r := router.New(h, middleware.NewAuth(cfg.JWTSecret, log), log)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.WithField("addr", srv.Addr).Info("HTTP-сервер запущен")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.WithError(err).Fatal("сервер аварийно завершился")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("останавливаюсь...")

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.WithError(err).Error("ошибка при остановке сервера")
	}
	log.Info("сервер остановлен")
}

func connectDB(cfg *config.Config, log *logrus.Logger) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	var pingErr error
	for i := 0; i < 15; i++ {
		if pingErr = db.Ping(); pingErr == nil {
			log.Info("подключение к базе установлено")
			return db, nil
		}
		log.WithError(pingErr).Warn("база ещё не готова, повтор через 2с...")
		time.Sleep(2 * time.Second)
	}
	return nil, pingErr
}
