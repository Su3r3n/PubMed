package model

import "time"

// Article — нормализованная модель статьи
type Article struct {
	PMID       string    `json:"article_id"`
	Title      string    `json:"title"`
	Abstract   string    `json:"abstract"`
	Authors    []string  `json:"authors"`
	PubDate    string    `json:"pub_date"`
	Source     string    `json:"source"`
	IngestedAt time.Time `json:"ingested_at"`
}

// DLQMessage — структура сообщения об ошибке для топика raw-articles-dlq
type DLQMessage struct {
	RawData   any       `json:"raw_data"`
	Error     string    `json:"error"`
	Attempts  int       `json:"attempts"`
	Timestamp time.Time `json:"timestamp"`
}
