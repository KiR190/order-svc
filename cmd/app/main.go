package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"orders-svc/config"
	"orders-svc/internal/cache"
	"orders-svc/internal/database"
	"orders-svc/internal/handler"
	"orders-svc/internal/queue"
	"orders-svc/internal/service"
)

func main() {
	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Инициализация кеша
	cache := cache.New(cfg.CacheSize)

	// Подключение к БД
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Инициализация сервиса
	orderService := service.New(cache, db, cfg.CacheSize)

	// Восстановление кеша из БД при старте
	if err := orderService.RestoreCacheFromDB(cache, db); err != nil {
		log.Printf("Failed to restore cache from DB: %v", err)
	}

	// Инициализация продюсера (для отправки сообщений в Kafaka по POST /order)
	producer := queue.NewProducer([]string{cfg.KafkaURL}, cfg.KafkaTopic)
	defer producer.Close()

	// Запуск Kafka consumer в горутине
	consumer := queue.NewConsumer([]string{cfg.KafkaURL}, cfg.KafkaTopic, "order-service-group", orderService)
	go func() {
		consumer.Start()
	}()
	defer consumer.Close()

	// Инициализация handler
	ginHandler := handler.NewHandler(orderService, producer)

	// Создаем HTTP сервер с настроенным роутером
	srv := &http.Server{
		Addr:    cfg.HTTPPort,
		Handler: ginHandler.GetRouter(),
	}

	// Запуск HTTP сервера
	go func() {
		log.Printf("Starting HTTP server on %s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	// Канал для получения сигналов ОС
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Ожидание сигнала завершения
	<-quit
	log.Println("Shutting down server...")

	// Создаем контекст с таймаутом для graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Останавливаем HTTP сервер
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server forced to shutdown: %v", err)
	} else {
		log.Println("HTTP server stopped gracefully")
	}

	// Закрываем Kafka consumer
	consumer.Close()
	log.Println("Kafka consumer stopped")

	// Закрываем Kafka producer
	if err := producer.Close(); err != nil {
		log.Printf("Error closing Kafka producer: %v", err)
	} else {
		log.Println("Kafka producer stopped")
	}

	// Закрываем подключение к БД
	db.Close()
	log.Println("Database connection closed")

	log.Println("Server exited properly")
}
