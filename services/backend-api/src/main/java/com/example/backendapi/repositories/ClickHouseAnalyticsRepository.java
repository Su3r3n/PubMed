package com.example.backendapi.repositories;

import com.example.backendapi.dto.AnalyticsOverviewDto;
import com.example.backendapi.dto.AuthorsStatsDto;
import com.example.backendapi.dto.JournalStatsDto;
import com.example.backendapi.dto.PublicationTrendDto;
import org.springframework.beans.factory.annotation.Qualifier;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public class ClickHouseAnalyticsRepository {

    private final JdbcTemplate clickHouseJdbcTemplate;

    public ClickHouseAnalyticsRepository(@Qualifier("clickHouseJdbcTemplate") JdbcTemplate clickHouseJdbcTemplate) {
        this.clickHouseJdbcTemplate = clickHouseJdbcTemplate;
    }

    // 1. Общая статистика по датасету
    public AnalyticsOverviewDto getOverviewStats() {
        String sql = """
            SELECT 
                count() AS total_articles,
                uniqExact(source) AS unique_journals,
                countIf(abstract != '') AS articles_with_abstract
            FROM biomed_analytics.articles
        """;

        return clickHouseJdbcTemplate.queryForObject(sql, (rs, rowNum) ->
                AnalyticsOverviewDto.builder()
                        .totalArticles(rs.getLong("total_articles"))
                        .uniqueJournals(rs.getLong("unique_journals"))
                        .articlesWithAbstract(rs.getLong("articles_with_abstract"))
                        .build()
        );
    }

    // 2. Топ журналов по числу публикаций
    public List<JournalStatsDto> getTopJournals(int limit) {
        String sql = """
            SELECT 
                source AS journal_name, 
                count() AS article_count
            FROM biomed_analytics.articles
            WHERE source != ''
            GROUP BY source
            ORDER BY article_count DESC
            LIMIT ?
        """;

        return clickHouseJdbcTemplate.query(sql, (rs, rowNum) ->
                        new JournalStatsDto(
                                rs.getString("journal_name"),
                                rs.getLong("article_count")
                        ),
                limit
        );
    }

    // 3. Топ авторов (разворачиваем массив авторов через ARRAY JOIN)
    public List<AuthorsStatsDto> getTopAuthors(int limit) {
        String sql = """
            SELECT 
                author AS author_name, 
                count() AS article_count
            FROM biomed_analytics.articles
            ARRAY JOIN authors AS author
            WHERE author != ''
            GROUP BY author
            ORDER BY article_count DESC
            LIMIT ?
        """;

        return clickHouseJdbcTemplate.query(sql, (rs, rowNum) ->
                        new AuthorsStatsDto(
                                rs.getString("author_name"),
                                rs.getLong("article_count")
                        ),
                limit
        );
    }

    // 4. Тренды публикаций по датам
    public List<PublicationTrendDto> getPublicationTrends(int limit) {
        String sql = """
            SELECT 
                pub_date, 
                count() AS article_count
            FROM biomed_analytics.articles
            WHERE pub_date != ''
            GROUP BY pub_date
            ORDER BY article_count DESC
            LIMIT ?
        """;

        return clickHouseJdbcTemplate.query(sql, (rs, rowNum) ->
                        new PublicationTrendDto(
                                rs.getString("pub_date"),
                                rs.getLong("article_count")
                        ),
                limit
        );
    }
}