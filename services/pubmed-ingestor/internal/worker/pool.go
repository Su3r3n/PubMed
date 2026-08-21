package worker

import (
	"context"
	"data_ingestion_service/internal/kafka"
	"data_ingestion_service/internal/model"
	"data_ingestion_service/internal/pubmed"
	"data_ingestion_service/internal/validator"
	"log"
	"sync"
)

type Pool struct {
	pubmedClient *pubmed.Client
	producer     *kafka.Producer

	numFetchers  int
	numProducers int

	jobsCh     chan model.FetchJob
	articlesCh chan model.Article

	fetchersWg sync.WaitGroup
	producerWg sync.WaitGroup
}

func NewPool(pubmedClient *pubmed.Client,
	producer *kafka.Producer,
	numfetchers, numProducers, bufferCup int,
) *Pool {
	return &Pool{
		pubmedClient: pubmedClient,
		producer:     producer,
		numFetchers:  numfetchers,
		numProducers: numProducers,
		jobsCh:       make(chan model.FetchJob),
		articlesCh:   make(chan model.Article, bufferCup),
	}
}
func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.numFetchers; i++ {
		p.fetchersWg.Add(1)
		go p.fetcherWorker(ctx, i)
	}

	for i := 0; i < p.numProducers; i++ {
		p.producerWg.Add(1)
		go p.produceWorker(ctx, i)
	}
	go func() {
		p.fetchersWg.Wait()
		close(p.articlesCh)
		log.Println("[WorkerPool] Fetchers finished. Closed Articles channel")
	}()
}

func (p *Pool) Submitjob(job model.FetchJob) {
	p.jobsCh <- job
}

func (p *Pool) CloseJobsChannel() {
	close(p.jobsCh)
}

func (p *Pool) Wait() {
	p.producerWg.Wait()
	log.Println("[WorkerPool] Pipeline graceful finished")
}
func (p *Pool) fetcherWorker(ctx context.Context, id int) {
	defer p.fetchersWg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-p.jobsCh:
			if !ok {
				return
			}

			ids, err := p.pubmedClient.FetchIDs(ctx, job)
			if err != nil {
				log.Println("[WorkerPool] Error fetching IDs for start=%d: %v:#", id, err, job.RetStart)
			}

			articles, err := p.pubmedClient.FetchSummaries(ctx, ids)
			if err != nil {
				log.Println("[WorkerPool] Error fetching summaries #", id, err)
			}

			for _, article := range articles {
				select {
				case <-ctx.Done():
					return
				case p.articlesCh <- article:
				}
			}
		}
	}
}

func (p *Pool) produceWorker(ctx context.Context, id int) {
	defer p.producerWg.Done()

	for article := range p.articlesCh {
		if err := validator.ValidateArticle(&article); err != nil {
			log.Println("[Producer %d] Validation failed for PMID %s: %v. Sending to DLQ.", id, article.PMID, err)
			_ = p.producer.ProduceDlq(ctx, article, err)
			continue
		}
		if err := p.producer.ProduceRaw(ctx, article); err != nil {
			log.Printf("[Producer %d] Failed to produce PMID %s to Kafka: %v", id, article.PMID, err)
			_ = p.producer.ProduceDlq(ctx, article, err)
		}
	}
}
