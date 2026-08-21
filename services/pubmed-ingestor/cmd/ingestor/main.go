package main

import (
	"context"
	"data_ingestion_service/internal/config"
	"data_ingestion_service/internal/ingestion"
	"data_ingestion_service/internal/kafka"
	"data_ingestion_service/internal/pubmed"
	"data_ingestion_service/internal/worker"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.Println("Starting PubMed Ingestion Service...")
	// 1. Чтение конфигурации
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	pubmedClient := pubmed.NewClient(
		cfg.PubMedBaseURL,
		cfg.PubMedAPIKey,
		cfg.RateLimitPerSec,
		cfg.HTTPTimeout,
		cfg.MaxRetries,
	)

	kafkaProducer := kafka.NewProducer(
		cfg.KafkaBrokers,
		cfg.TopicRawArticles,
		cfg.TopicDLQ,
	)
	defer func() {
		log.Println("Flushing & closing Kafka producer...")
		_ = kafkaProducer.Close()
	}()

	workerPool := worker.NewPool(
		pubmedClient,
		kafkaProducer,
		cfg.NumFetcherWorkers,
		cfg.NumProducerWorkers,
		cfg.ArticlesBufferCap,
	)

	ingestionService := ingestion.NewService(
		pubmedClient,
		workerPool,
		cfg.BatchSize,
		cfg.SearchTerm,
	)

	workerPool.Start(ctx)

	go func() {
		if err := ingestionService.Run(ctx); err != nil && err != context.Canceled {
			log.Printf("[Main] Ingestion service error: %v", err)
		}
	}()

	go func() {
		sig := <-sigChan
		log.Printf("[Main] Received signal %v. Initiating graceful shutdown...", sig)
		cancel()
	}()

	workerPool.Wait()
	log.Println("Pubmed Ingestion Service successfully stopped ")
	/*
		прочитать config
		       ↓
		создать logger
		       ↓
		создать PubMed client
		       ↓
		создать Kafka producer
		       ↓
		создать workers
		       ↓
		запустить ingestion
		       ↓
		ждать shutdown
		       ↓
		корректно закрыть всё
	*/
}
