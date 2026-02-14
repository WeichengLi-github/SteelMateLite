-- 3. 报价单主表
CREATE TABLE IF NOT EXISTS quote (
    id BIGINT PRIMARY KEY,
    quote_no VARCHAR(50) UNIQUE NOT NULL,
    customer_name VARCHAR(100),
    total_weight DECIMAL(12, 3),
    total_amount DECIMAL(15, 2),
    status VARCHAR(20) DEFAULT 'DRAFT',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 4. 报价单明细
CREATE TABLE IF NOT EXISTS quote_item (
    id BIGINT PRIMARY KEY,
    quote_id BIGINT NOT NULL,
    product_id BIGINT NOT NULL,
    target_weight DECIMAL(12, 3) NOT NULL,
    unit_price DECIMAL(12, 2) NOT NULL,
    price_strategy VARCHAR(20),
    margin_rate DECIMAL(5, 4),
    subtotal DECIMAL(15, 2) NOT NULL
);

-- 5. 货源分配流水
CREATE TABLE IF NOT EXISTS sourcing_allocation (
    id BIGINT PRIMARY KEY,
    quote_item_id BIGINT NOT NULL,
    source_type VARCHAR(20) NOT NULL,
    source_id BIGINT,
    allocated_weight DECIMAL(12, 3) NOT NULL,
    cost_price DECIMAL(12, 2) NOT NULL
);
