// Library Management API — точка входа.
// Запуск: go run ./cmd/server  (настройки — в .env или переменных окружения)
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AppakGQ/library-management-api/internal/config"
	"github.com/AppakGQ/library-management-api/internal/database"
	"github.com/AppakGQ/library-management-api/internal/handlers"
	"github.com/AppakGQ/library-management-api/internal/repository"
	"github.com/AppakGQ/library-management-api/internal/router"
	"github.com/AppakGQ/library-management-api/internal/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("конфигурация: %v", err)
	}

	ctx := context.Background()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if db == nil {
		log.Fatalf("PostgreSQL: %v", err)
	}
	defer db.Close()
	if err != nil {
		// Сервер всё равно стартует: /api/health/db и запросы к данным вернут 503,
		// пул переподключится, когда PostgreSQL станет доступен.
		log.Printf("ВНИМАНИЕ: PostgreSQL недоступен при старте: %v", err)
	} else {
		log.Println("PostgreSQL: подключение установлено")
	}

	// repository → services → handlers
	txm := repository.NewTxManager(db)
	bookRepo := repository.NewBookRepository(db)
	readerRepo := repository.NewReaderRepository(db)
	loanRepo := repository.NewLoanRepository(db)
	userRepo := repository.NewUserRepository(db)

	tokens := services.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	handler := router.New(router.Handlers{
		Health:  handlers.NewHealthHandler(db),
		Auth:    handlers.NewAuthHandler(services.NewAuthService(userRepo, tokens)),
		Books:   handlers.NewBookHandler(services.NewBookService(bookRepo, loanRepo, txm)),
		Readers: handlers.NewReaderHandler(services.NewReaderService(readerRepo, loanRepo, txm)),
		Loans:   handlers.NewLoanHandler(services.NewLoanService(bookRepo, readerRepo, loanRepo, txm)),
	}, router.Config{Tokens: tokens, RequestTimeout: cfg.QueryTimeout})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("Library Management API запущен на http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	// Корректное завершение по Ctrl+C / SIGTERM.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("остановка сервера…")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
