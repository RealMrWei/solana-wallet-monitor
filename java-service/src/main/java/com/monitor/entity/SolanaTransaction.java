package com.monitor.entity;

import com.fasterxml.jackson.annotation.JsonProperty;
import lombok.Data;
import java.time.LocalDateTime;

@Data
public class SolanaTransaction {
    private Long id;

    private String address;

    @JsonProperty("tx_hash")
    private String txHash;

    @JsonProperty("from_addr")
    private String fromAddr;

    @JsonProperty("to_addr")
    private String toAddr;

    private Double amount;

    private LocalDateTime createdAt;
}