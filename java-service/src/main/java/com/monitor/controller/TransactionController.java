package com.monitor.controller;

import com.monitor.entity.SolanaTransaction;
import com.monitor.service.TransactionService;

import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;
import java.util.List;

@RestController
@RequestMapping("/api/transactions")
public class TransactionController {

    @Autowired
    private TransactionService service;

    @PostMapping(value = "/save", consumes = "application/json")
    public String save(@RequestBody SolanaTransaction tx) {
        System.out.println("save tx: " + tx);
        service.save(tx);
        return "success";
    }

    @GetMapping("/list")
    public List<SolanaTransaction> list(@RequestParam String address) {
        return service.getByAddress(address);
    }
}