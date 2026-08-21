package com.example.backendapi.repositories;

import com.example.backendapi.dto.SearchResultDto;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Qualifier;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public class VectorSearchRepository {

    private final JdbcTemplate jdbcTemplate; // Основной JdbcTemplate для PostgreSQL


    public VectorSearchRepository(@Qualifier("postgresJdbcTemplate") JdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    // Поиск похожих статей по PMID существующей статьи через pgvector HNSW
    public List<SearchResultDto> findSimilarByArticleId(String articleId, int topK) {
        String sql = """
            WITH target_art AS (
                SELECT embedding 
                FROM article_embeddings 
                WHERE article_id = ? 
                LIMIT 1
            )
            SELECT 
                ae.article_id,
                ae.chunk_index,
                ae.chunk_text,
                (1 - (ae.embedding <=> t.embedding)) AS similarity
            FROM article_embeddings ae, target_art t
            WHERE ae.article_id != ?
            ORDER BY ae.embedding <=> t.embedding
            LIMIT ?;
        """;

        return jdbcTemplate.query(
                sql,
                (rs, rowNum) -> SearchResultDto.builder()
                        .articleId(rs.getString("article_id"))
                        .chunkIndex(rs.getInt("chunk_index"))
                        .chunkText(rs.getString("chunk_text"))
                        .similarity(rs.getDouble("similarity"))
                        .build(),
                articleId,
                articleId,
                topK
        );
    }
}