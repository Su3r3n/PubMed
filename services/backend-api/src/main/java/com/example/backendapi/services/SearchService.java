package com.example.backendapi.services;

import com.example.backendapi.dto.SearchResultDto;
import com.example.backendapi.repositories.VectorSearchRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.cache.annotation.Cacheable;
import org.springframework.stereotype.Service;

import java.util.List;

@Slf4j
@Service
@RequiredArgsConstructor
public class SearchService {

    private final VectorSearchRepository vectorSearchRepository;

    @Cacheable(value = "similar-articles", key = "#articleId + '-' + #topK")
    public List<SearchResultDto> getSimilarArticles(String articleId, int topK) {
        log.info("🔎 Performing semantic vector search in pgvector for article ID: {} (topK: {})...", articleId, topK);
        return vectorSearchRepository.findSimilarByArticleId(articleId, topK);
    }
}