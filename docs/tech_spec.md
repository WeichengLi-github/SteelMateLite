# SteelMate Lite 技术规范书 (Technical Specification)

## 1. 系统架构 (Architecture)

```mermaid
graph TD
    subgraph "Client (Mobile/PC)"
        Vue["Vue 3 (Vite)"]
        Vant["Vant UI (Mobile)"]
        PDF["PDF Viewer"]
    end

    subgraph "Server (老板电脑)"
        Go["Go Backend (Gin)"]
        GORM["GORM (ORM Layer)"]
        Auth["Simple Auth (JWT/Session)"]
        ImageProc["Image Processor (WebP/Resize)"]
        Fpdf["gofpdf (PDF Engine)"]
    end

    subgraph "Storage"
        SQLite["SQLite (Database File)"]
        FS["File System (Images/PDFs)"]
    end

    Vue -- "REST API (HTTP/JSON)" --> Go
    Go -- "Query/Update" --> GORM
    GORM -- "Persistence" --> SQLite
    Go -- "Read/Write" --> FS
```

## 2. 数据库设计 (Database Schema)

### 2.1 产品规格表 (products)
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| id | INTEGER | 主键 |
| name | TEXT | 类型 (如：工字钢, 镀锌管) |
| spec | TEXT | 规格型号 (如：1寸, 20#) |
| weight_per_unit | REAL | 理论理重 (kg/m 或 kg/支) |
| unit | TEXT | 基本单位 (支/件) |

### 2.2 今日报价表 (price_matrices)
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| id | INTEGER | 主键 |
| product_id | INTEGER | 关联产品 |
| vendor_name | TEXT | 厂商名称 |
| base_price | REAL | 今日基准单价 |
| update_date | DATE | 报价日期 |

### 2.3 库存表 (inventories)
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| id | INTEGER | 主键 |
| product_id | INTEGER | 关联产品 |
| stock_pcs | INTEGER | 实时支数 |
| stock_weight | REAL | 实时吨数 |
| location_note | TEXT | 位置备注 (文字) |
| alert_limit | REAL | 预警阈值 |

### 2.4 库存图片历史 (inventory_images)
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| id | INTEGER | 主键 |
| inventory_id | INTEGER | 关联库存 |
| image_path | TEXT | 图片存储路径 |
| is_latest | BOOLEAN | 是否为当前展示图 |
| snapshot_at | DATETIME | 拍摄时间 |

## 3. 核心 API 路径

- `POST /api/auth/login` - 登录（admin/sales）
- `GET /api/market/prices` - 获取当日行情
- `POST /api/inventory/upload` - 拍照入库（含图片压缩）
- `POST /api/quote/generate` - 生成报价/对比利润
- `POST /api/order/contract` - 生成合同 PDF

## 4. 安全说明
- **局域网访问控制**：仅允许指定 IP 段访问。
- **权限隔离**：后端拦截器根据角色（老板开关）动态决定接口返回中是否包含 `cost_price` 和 `profit` 字段。
- **数据备份**：支持一键打包 `steelmate.db` 数据库文件。
