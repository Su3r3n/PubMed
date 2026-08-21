package validator

import (
	"data_ingestion_service/internal/model"
	"errors"
	"strings"
)

var (
	ErrEmptyPMID  = errors.New("article PMID is required")
	ErrEmptyTitle = errors.New("article Title is required")
)

func ValidateArticle(a *model.Article) error {
	if strings.TrimSpace(a.PMID) == "" {
		return ErrEmptyPMID
	}
	if strings.TrimSpace(a.Title) == "" {
		return ErrEmptyTitle
	}
	return nil
}
