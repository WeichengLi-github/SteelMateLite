-- 9. 客户档案表
CREATE TABLE IF NOT EXISTS customer (
    id BIGINT PRIMARY KEY,
    company_name VARCHAR(200) NOT NULL,
    legal_person VARCHAR(100),
    tax_no VARCHAR(50),
    address TEXT,
    bank_name VARCHAR(200),
    bank_account VARCHAR(100),
    phone VARCHAR(50),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
