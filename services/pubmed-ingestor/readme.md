pubmed-ingestor/
├── cmd/
│   └── ingestor/
│       └── main.go              # Точка входа, DI, перехват сигналов ОС и Graceful Shutdown
├── internal/
│   ├── config/
│   │   └── config.go            # Чтение конфигурации из ENV
│   ├── model/
│   │   ├── article.go           # Модель статьи и DLQ-сообщения
│   │   └── job.go               # Модель задания (пагинация)
│   ├── validator/
│   │   └── validator.go         # Валидация обязательных полей
│   ├── pubmed/
│   │   └── client.go            # E-utilities HTTP клиент (ESearch, ESummary), retry, backoff
│   ├── kafka/
│   │   └── producer.go          # Отправка сообщений в raw-articles и raw-articles-dlq
│   ├── worker/
│   │   └── pool.go              # Worker pool: пайплайн каналов (Jobs -> Articles -> Kafka)
│   └── ingestion/
│       └── service.go           # Оркестратор: расчет пагинации и запуск сбора
└── go.mod