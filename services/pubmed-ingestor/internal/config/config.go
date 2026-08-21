package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	PubMedBaseURL   string
	PubMedAPIKey    string
	SearchTerm      string
	RateLimitPerSec int
	HTTPTimeout     time.Duration
	MaxRetries      int

	KafkaBrokers     []string
	TopicRawArticles string
	TopicDLQ         string

	NumFetcherWorkers  int
	NumProducerWorkers int
	ArticlesBufferCap  int
	BatchSize          int
}

func Load() *Config {
	return &Config{
		PubMedBaseURL:   getEnv("PUBMED_BASE_URL", "https://eutils.ncbi.nlm.nih.gov/entrez/eutils"),
		PubMedAPIKey:    getEnv("PUBMED_API_KEY", ""), // Пусто, если нет ключа
		SearchTerm:      getEnv("SEARCH_TERM", "biology[Title/Abstract]"),
		RateLimitPerSec: getEnvAsInt("RATE_LIMIT_RPS", 2), // 3 rps без ключа, 10 с ключом
		HTTPTimeout:     time.Duration(getEnvAsInt("HTTP_TIMEOUT_SEC", 15)) * time.Second,
		MaxRetries:      getEnvAsInt("MAX_RETRIES", 5),

		KafkaBrokers:     []string{getEnv("KAFKA_BROKER", "localhost:9092")},
		TopicRawArticles: getEnv("KAFKA_TOPIC_RAW", "raw-articles"),
		TopicDLQ:         getEnv("KAFKA_TOPIC_DLQ", "raw-articles-dlq"),

		NumFetcherWorkers:  getEnvAsInt("FETCHER_WORKERS", 2),
		NumProducerWorkers: getEnvAsInt("PRODUCER_WORKERS", 2),
		ArticlesBufferCap:  getEnvAsInt("ARTICLES_BUFFER_CAP", 500), // Backpressure буфер
		BatchSize:          getEnvAsInt("BATCH_SIZE", 100),
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}
