-- 1. 产品标准库
CREATE TABLE IF NOT EXISTS product_standard (
    id BIGINT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    spec VARCHAR(100) NOT NULL,
    material VARCHAR(50),
    theoretical_weight DECIMAL(10, 5) NOT NULL,
    aliases TEXT, -- 存储JSON格式的别名
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 2. 库存批次 (方案 A 核心)
CREATE TABLE IF NOT EXISTS stock_batch (
    id BIGINT PRIMARY KEY,
    product_id BIGINT NOT NULL,
    batch_no VARCHAR(50) UNIQUE NOT NULL,
    purchase_price DECIMAL(12, 2) NOT NULL,
    is_tax_included BOOLEAN DEFAULT 1,
    initial_weight DECIMAL(12, 3) NOT NULL,
    current_weight DECIMAL(12, 3) NOT NULL,
    locked_weight DECIMAL(12, 3) DEFAULT 0,
    location_note TEXT,
    latest_image_path VARCHAR(255),
    purchased_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
