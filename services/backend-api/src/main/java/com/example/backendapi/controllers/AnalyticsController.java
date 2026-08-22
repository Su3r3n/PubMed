package com.example.backendapi.controllers;

import com.example.backendapi.dto.*;
import com.example.backendapi.services.AnalyticsService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/v1/analytics")
@RequiredArgsConstructor
@Tag(name = "Analytics", description = "Аналитические эндпоинты по научной литературе из ClickHouse DWH")
public class AnalyticsController {

    private final AnalyticsService analyticsService;

    @GetMapping("/overview")
    @Operation(summary = "Общая сводка по собранным статьям")
    public ResponseEntity<AnalyticsOverviewDto> getOverview() {
        return ResponseEntity.ok(analyticsService.getOverview());
    }

    @GetMapping("/top-journals")
    @Operation(summary = "Топ научных журналов по количеству публикаций")
    public ResponseEntity<List<JournalStatsDto>> getTopJournals(
            @RequestParam(defaultValue = "10") int limit) {
        return ResponseEntity.ok(analyticsService.getTopJournals(limit));
    }

    @GetMapping("/top-authors")
    @Operation(summary = "Топ продуктивных авторов")
    public ResponseEntity<List<AuthorsStatsDto>> getTopAuthors(
            @RequestParam(defaultValue = "10") int limit) {
        return ResponseEntity.ok(analyticsService.getTopAuthors(limit));
    }

    @GetMapping("/trends")
    @Operation(summary = "Тренды и даты публикаций")
    public ResponseEntity<List<PublicationTrendDto>> getTrends(
            @RequestParam(defaultValue = "10") int limit) {
        return ResponseEntity.ok(analyticsService.getPublicationTrends(limit));
    }
}