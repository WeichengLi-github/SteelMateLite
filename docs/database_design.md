# SteelMate Lite 数据库设计文档

## ER 关系图

```mermaid
erDiagram
    PRODUCTS ||--o{ PRICE_HISTORY : has
    PRODUCTS ||--o{ INVENTORY_BATCHES : has
    INVENTORY_BATCHES ||--o{ INVENTORY_IMAGES : has
    CUSTOMERS ||--o{ ORDERS : places
    ORDERS ||--o{ ORDER_ITEMS : contains
    ORDERS ||--o{ PAYMENTS : receives
    ORDERS ||--o{ CONTRACTS : generates
    PEERS ||--o{ ORDERS : supplies
    PEERS ||--o{ RECONCILIATION_LINKS : has

    PRODUCTS {
        int id PK
        string name
        string spec
        float weight_per_unit
        string unit
        float default_tax_rate
    }

    PRICE_HISTORY {
        int id PK
        int product_id FK
        string vendor_name
        float price
        string price_type
        datetime created_at
    }

    INVENTORY_BATCHES {
        int id PK
        int product_id FK
        float batch_cost
        int quantity_pcs
        float quantity_weight
        int locked_pcs
        float locked_weight
        datetime purchased_at
    }

    INVENTORY_IMAGES {
        int id PK
        int batch_id FK
        string image_path
        string location_note
        boolean is_latest
        datetime snapshot_at
    }

    CUSTOMERS {
        int id PK
        string company_name
        string legal_person
        string contact_name
        string phone
        string bank_account
        datetime created_at
    }

    ORDERS {
        int id PK
        string order_no
        int customer_id FK
        int peer_id FK
        string source_type
        string status
        float total_amount
        float paid_amount
        datetime created_at
    }

    ORDER_ITEMS {
        int id PK
        int order_id FK
        int product_id FK
        int quantity_pcs
        float quantity_weight
        float unit_price
        float cost_price
        float subtotal
    }

    PAYMENTS {
        int id PK
        int order_id FK
        float amount
        string payment_method
        string note
        datetime paid_at
    }

    CONTRACTS {
        int id PK
        int order_id FK
        string contract_no
        string pdf_path
        datetime delivery_date
        datetime created_at
    }

    PEERS {
        int id PK
        string company_name
        string contact_name
        string phone
    }

    RECONCILIATION_LINKS {
        int id PK
        int peer_id FK
        string token
        datetime start_date
        datetime end_date
        datetime expires_at
    }
```

---

## 表结构详细说明

### 1. products（产品规格表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | 自增主键 |
| name | TEXT | NOT NULL | 类型（如：螺纹钢、工字钢） |
| spec | TEXT | NOT NULL | 规格型号（如：φ20、10#） |
| weight_per_unit | REAL | | 理论单位重量（kg/米 或 kg/支） |
| unit | TEXT | DEFAULT '吨' | 基本单位（吨/支/件） |
| default_tax_rate | REAL | DEFAULT 0.13 | 默认税率 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

**索引**：
- `idx_name_spec` ON (name, spec) - 加速规格查询

---

### 2. price_history（价格历史表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| product_id | INTEGER | FK → products.id | |
| vendor_name | TEXT | NOT NULL | 厂商名称（如：沙钢、永钢） |
| price | REAL | NOT NULL | 基准价 |
| price_type | TEXT | NOT NULL | 含税/裸价 (enum: 'taxed', 'bare') |
| remark | TEXT | | 备注 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | 录入时间 |

**索引**：
- `idx_product_date` ON (product_id, created_at DESC) - 查询近期价格

**业务规则**：
- 同一产品同一天可多次插入记录（不覆盖）
- 前端查询时取 `MAX(created_at)` 作为最新价格

---

### 3. inventory_batches（库存批次表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| product_id | INTEGER | FK → products.id | |
| batch_cost | REAL | NOT NULL | 本批次进货成本（元/吨） |
| quantity_pcs | INTEGER | DEFAULT 0 | 支数/件数 |
| quantity_weight | REAL | NOT NULL | 实际吨数 |
| locked_pcs | INTEGER | DEFAULT 0 | 锁定支数 |
| locked_weight | REAL | DEFAULT 0.0 | 锁定吨数 |
| alert_threshold | REAL | | 预警阈值（吨） |
| purchased_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | 进货时间 |

**计算字段**（应用层计算）：
- `available_weight = quantity_weight - locked_weight` - 可售库存

**业务规则**：
- 加权平均成本 = `SUM(batch_cost × quantity_weight) / SUM(quantity_weight)`
- 锁货时，优先扣减最早批次（先进先出）

---

### 4. inventory_images（库存图片表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| batch_id | INTEGER | FK → inventory_batches.id | |
| image_path | TEXT | NOT NULL | 相对路径（如：/uploads/inv_20260123_001.webp） |
| location_note | TEXT | | 位置备注文字 |
| is_latest | BOOLEAN | DEFAULT TRUE | 是否当前展示图 |
| action_type | TEXT | | 操作类型（入库/出库/盘点） |
| snapshot_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

**索引**：
- `idx_batch_latest` ON (batch_id, is_latest) - 快速查当前图

**业务规则**：
- 每次上传新图时，将旧图的 `is_latest` 置为 FALSE
- 保留期 = `CURRENT_DATE - 180天`，超期图片归档

---

### 5. customers（客户档案表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| company_name | TEXT | NOT NULL | 公司全称 |
| legal_person | TEXT | | 法人代表 |
| contact_name | TEXT | | 联系人姓名 |
| phone | TEXT | UNIQUE | 手机号 |
| bank_account | TEXT | | 银行账号 |
| address | TEXT | | 地址 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

**索引**：
- `idx_company_name` ON (company_name) - 支持模糊搜索

---

### 6. orders（订单主表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| order_no | TEXT | UNIQUE NOT NULL | 订单编号（如：20260123-WK-001） |
| customer_id | INTEGER | FK → customers.id | |
| peer_id | INTEGER | FK → peers.id, NULLABLE | 调货供应商（自有库存时为NULL） |
| source_type | TEXT | NOT NULL | 货源类型（own/peer） |
| status | TEXT | NOT NULL | 状态（pending/locked/shipping/partial_paid/completed/cancelled） |
| total_amount | REAL | NOT NULL | 订单总额 |
| paid_amount | REAL | DEFAULT 0.0 | 已付金额 |
| tax_included | BOOLEAN | DEFAULT TRUE | 是否含税 |
| shipping_fee | REAL | DEFAULT 0.0 | 运费 |
| driver_name | TEXT | | 司机姓名 |
| driver_phone | TEXT | | 司机电话 |
| driver_collect | REAL | | 司机代收金额 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | | |

**索引**：
- `idx_customer_status` ON (customer_id, status)
- `idx_created_at` ON (created_at DESC)

---

### 7. order_items（订单明细表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| order_id | INTEGER | FK → orders.id | |
| product_id | INTEGER | FK → products.id | |
| quantity_pcs | INTEGER | | 支数 |
| quantity_weight | REAL | NOT NULL | 吨数 |
| unit_price | REAL | NOT NULL | 销售单价（元/吨） |
| cost_price | REAL | | 成本价（加权平均或调货进价） |
| subtotal | REAL | NOT NULL | 小计金额 |

---

### 8. payments（付款记录表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| order_id | INTEGER | FK → orders.id | |
| amount | REAL | NOT NULL | 付款金额 |
| payment_method | TEXT | NOT NULL | 付款方式（cash/transfer/driver_collect） |
| note | TEXT | | 备注（如：司机小李代收） |
| paid_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

**业务规则**：
- 每次插入记录后，更新 `orders.paid_amount += amount`
- 当 `paid_amount >= total_amount` 时，订单状态 → `completed`

---

### 9. contracts（合同表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| order_id | INTEGER | FK → orders.id | |
| contract_no | TEXT | UNIQUE NOT NULL | 合同编号 |
| pdf_path | TEXT | | PDF文件路径 |
| delivery_date | DATE | | 交货日期（可修改） |
| terms | TEXT | | 固定条款 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

---

### 10. peers（同行信息表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| company_name | TEXT | NOT NULL | 同行公司名 |
| contact_name | TEXT | | 联系人 |
| phone | TEXT | | 电话 |
| wechat | TEXT | | 微信号 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

---

### 11. reconciliation_links（对账链接表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PRIMARY KEY | |
| peer_id | INTEGER | FK → peers.id | |
| token | TEXT | UNIQUE NOT NULL | 访问令牌（UUID） |
| start_date | DATE | NOT NULL | 对账起始日期 |
| end_date | DATE | NOT NULL | 对账截止日期 |
| total_amount | REAL | | 合计应付金额 |
| expires_at | DATETIME | NOT NULL | 链接过期时间（默认7天后） |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

**业务规则**：
- 访问链接时，检查 `CURRENT_TIMESTAMP < expires_at`
- 对账明细动态查询：`SELECT * FROM orders WHERE peer_id = ? AND created_at BETWEEN start_date AND end_date`

---

### 12. system_settings（系统配置表）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| key | TEXT | PRIMARY KEY | 配置键（如：default_tax_rate） |
| value | TEXT | NOT NULL | 配置值（JSON字符串） |
| updated_at | DATETIME | | |

**预置配置**：
```json
{
  "default_tax_rate": 0.13,
  "image_retention_days": 180,
  "link_expiry_days": 7,
  "sales_see_profit": false,
  "cost_calculation_method": "weighted_average"
}
```

---

## 数据迁移与清理策略

1. **历史照片清理**：
   - 每日凌晨执行定时任务，删除 `snapshot_at < CURRENT_DATE - 180天` 的图片文件
   - 数据库记录保留，仅删除物理文件

2. **价格历史归档**：
   - 超过1年的价格记录移至 `price_history_archive` 表

3. **订单归档**：
   - 已完成订单超过2年，移至归档表，减轻主表压力
