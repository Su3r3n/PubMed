package com.example.backendapi.dto;

import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.io.Serializable;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class AnalyticsOverviewDto implements Serializable {
    private long totalArticles;
    private long uniqueJournals;
    private long articlesWithAbstract;
}
