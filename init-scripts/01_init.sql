-- Solana 钱包监控系统数据库初始化脚本
-- 数据库: solana_monitor

-- 创建交易记录表
CREATE TABLE IF NOT EXISTS solana_transactions (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    address VARCHAR(100) NOT NULL COMMENT '监控地址',
    tx_hash VARCHAR(200) NOT NULL COMMENT '交易哈希',
    from_addr VARCHAR(100) COMMENT '发送方地址',
    to_addr VARCHAR(100) COMMENT '接收方地址',
    amount DECIMAL(20, 8) COMMENT '交易金额',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_address (address),
    INDEX idx_tx_hash (tx_hash),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Solana交易记录表';
