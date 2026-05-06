package com.monitor.mapper;

import com.monitor.entity.SolanaTransaction;
import org.apache.ibatis.annotations.Insert;
import org.apache.ibatis.annotations.Select;
import java.util.List;

public interface TransactionMapper {
    @Insert("INSERT INTO solana_transactions(address,tx_hash,from_addr,to_addr,amount) " +
            "VALUES(#{address},#{txHash},#{fromAddr},#{toAddr},#{amount})")
    void insert(SolanaTransaction tx);

    @Select("SELECT * FROM solana_transactions WHERE address=#{address}")
    List<SolanaTransaction> findByAddress(String address);
}