package com.monitor.service;

import com.monitor.entity.SolanaTransaction;
import com.monitor.mapper.TransactionMapper;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;
import java.util.List;

@Service
public class TransactionService {
    @Autowired
    private TransactionMapper mapper;

    public void save(SolanaTransaction tx) {
        mapper.insert(tx);
    }

    public List<SolanaTransaction> getByAddress(String address) {
        return mapper.findByAddress(address);
    }
}