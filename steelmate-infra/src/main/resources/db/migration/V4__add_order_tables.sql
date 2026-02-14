-- 6. 订单主表
CREATE TABLE IF NOT EXISTS orders (
    id BIGINT PRIMARY KEY,
    order_no VARCHAR(50) UNIQUE NOT NULL,
    quote_id BIGINT, -- 来源报价单
    customer_name VARCHAR(100),
    total_amount DECIMAL(15, 2),
    status VARCHAR(20) DEFAULT 'PENDING', -- PENDING, LOCKED, SHIPPED, COMPLETED, CANCELLED
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 7. 理货任务表 (视觉闭环用)
CREATE TABLE IF NOT EXISTS inventory_check_task (
    id BIGINT PRIMARY KEY,
    batch_id BIGINT NOT NULL,
    order_id BIGINT NOT NULL,
    status VARCHAR(20) DEFAULT 'TODO', -- TODO, DONE
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
