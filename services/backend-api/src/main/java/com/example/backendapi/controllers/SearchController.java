package com.example.backendapi.controllers;

import com.example.backendapi.dto.SearchResultDto;
import com.example.backendapi.services.SearchService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/v1/search")
@RequiredArgsConstructor
@Tag(name = "Semantic Search", description = "Семантический векторный поиск по статьям через PostgreSQL pgvector")
public class SearchController {

    private final SearchService searchService;

    @GetMapping("/similar/{articleId}")
    @Operation(summary = "Поиск семантически похожих статей по PMID статьи")
    public ResponseEntity<List<SearchResultDto>> getSimilarArticles(
            @PathVariable String articleId,
            @RequestParam(defaultValue = "5") int topK) {

        List<SearchResultDto> results = searchService.getSimilarArticles(articleId, topK);
        return ResponseEntity.ok(results);
    }
}