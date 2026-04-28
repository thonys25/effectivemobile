package main

import (
	"database/sql"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
	_ "goeffective/docs"
	"goeffective/internal/handlers"
	"goeffective/internal/repository"
	"goeffective/internal/services"
	"goeffective/pkg/config"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.MustLoad()

	logger, err := zap.NewProduction()
	if err != nil {
		return
	}
	defer logger.Sync()

	db, err := sql.Open("postgres", cfg.DatabaseURL())
	if err != nil {
		logger.Fatal("failed to open database", zap.Error(err))
	}

	if err := db.Ping(); err != nil {
		logger.Fatal("failed to ping database", zap.Error(err))
		return
	}

	// Репозиторий
	repo := repository.NewSubscriptionRepository(db)
	serv := services.NewSubscriptionService(repo)

	h := handlers.NewSubscriptionHandler(serv, logger)

	r := mux.NewRouter()

	r.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// Все подписки юзера
	r.HandleFunc("/subscriptions", h.List).Methods("GET")
	// Добавить подписку
	r.HandleFunc("/subscriptions", h.Create).Methods("POST")
	// Получить стоимость
	r.HandleFunc("/subscriptions/cost", h.Filter).Methods("GET")
	// Получить подписку по айдишке
	r.HandleFunc("/subscriptions/{id:[0-9]+}", h.Get).Methods("GET")
	// Обновить подписку (по айди)
	r.HandleFunc("/subscriptions/{id:[0-9]+}", h.Update).Methods("PUT")
	// Удалить по айди
	r.HandleFunc("/subscriptions/{id:[0-9]+}", h.Delete).Methods("DELETE")

	server := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	go func() {
		sign := make(chan os.Signal, 1)
		signal.Notify(sign, syscall.SIGINT, syscall.SIGTERM)

		<-sign

		logger.Info("Завершаем работу сервера по сигналу")
		server.Close()
	}()

	logger.Info("server started", zap.String("port", cfg.ServerPort))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal("failed", zap.Error(err))
	}
}
