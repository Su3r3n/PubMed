package ingestion

import (
	"context"
	"data_ingestion_service/internal/model"
	"data_ingestion_service/internal/pubmed"
	"data_ingestion_service/internal/worker"
	"log"
)

type Service struct {
	pubmedClient *pubmed.Client
	workerPool   *worker.Pool
	batchSize    int
	searchTerm   string
}

func NewService(client *pubmed.Client,
	pool *worker.Pool,
	batchSize int,
	searchTerm string) *Service {
	return &Service{
		pubmedClient: client,
		workerPool:   pool,
		batchSize:    batchSize,
		searchTerm:   searchTerm,
	}
}

func (s *Service) Run(ctx context.Context) error {
	log.Printf("[IngestionService] Searching for total articles with term: '%s'", s.searchTerm)
	totalCount, err := s.pubmedClient.Search(ctx, s.searchTerm)
	if err != nil {
		return err
	}
	log.Printf("[IngestionService] Found %d articles in PubMed. Generating fetch jobs...", totalCount)

	for start := 0; start < totalCount; start += s.batchSize {
		select {
		case <-ctx.Done():
			log.Println("[IngestionService] Ingestion cancelled by context.")
			return ctx.Err()
		default:
			job := model.FetchJob{
				Term:     s.searchTerm,
				RetStart: start,
				RetMax:   s.batchSize,
			}
			s.workerPool.Submitjob(job)
		}
	}
	s.workerPool.CloseJobsChannel()
	return nil
}
