-- 8. 对账外链表
CREATE TABLE IF NOT EXISTS reconciliation_link (
    id BIGINT PRIMARY KEY,
    peer_id BIGINT NOT NULL,
    token VARCHAR(64) UNIQUE NOT NULL,
    expire_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
