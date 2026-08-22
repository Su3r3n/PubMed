package com.example.backendapi.services;

import com.example.backendapi.dto.AnalyticsOverviewDto;
import com.example.backendapi.dto.AuthorsStatsDto;
import com.example.backendapi.dto.JournalStatsDto;
import com.example.backendapi.dto.PublicationTrendDto;
import com.example.backendapi.repositories.ClickHouseAnalyticsRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.cache.annotation.Cacheable;
import org.springframework.stereotype.Service;

import java.util.List;

@Slf4j
@Service
@RequiredArgsConstructor
public class AnalyticsService {

    private final ClickHouseAnalyticsRepository analyticsRepository;

    @Cacheable(value = "analytics-overview", key = "'overview'")
    public AnalyticsOverviewDto getOverview() {
        log.info("Fetching overview analytics from ClickHouse...");
        return analyticsRepository.getOverviewStats();
    }
    @Cacheable(value = "analytics-top-journals", key = "#limit")
    public List<JournalStatsDto> getTopJournals(int limit) {
        log.info("Fetching top {} journals from ClickHouse...", limit);
        return analyticsRepository.getTopJournals(limit);
    }
    @Cacheable(value = "analytics-top-journals", key = "#limit")
    public List<AuthorsStatsDto> getTopAuthors(int limit) {
        log.info("Fetching top {} authors from ClickHouse...", limit);
        return analyticsRepository.getTopAuthors(limit);
    }
    @Cacheable(value = "analytics-trend", key = "#limit")
    public List<PublicationTrendDto> getPublicationTrends(int limit) {
        log.info("Fetching publication trends (limit: {}) from ClickHouse...", limit);
        return analyticsRepository.getPublicationTrends(limit);
    }
}