package com.example.backendapi.dto;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.io.Serializable;

@Data
@NoArgsConstructor
@AllArgsConstructor
public class JournalStatsDto implements Serializable {
    private String journalName;
    private long articleCount;
}
