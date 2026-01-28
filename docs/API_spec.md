# SteelMate Lite API 接口规范

##  基础信息

- **Base URL（局域网）**：`http://{server_ip}:8080/api`
- **认证方式**：Session Cookie（登录后30分钟有效）
- **响应格式**：JSON
- **时间格式**：ISO 8601 (`2026-01-23T10:00:00+08:00`)
- **错误码规范**：
  - `200` - 成功
  - `400` - 请求参数错误
  - `401` - 未登录/会话过期
  - `403` - 无权限（如销售访问成本数据）
  - `404` - 资源不存在
  - `500` - 服务器内部错误

---

## 1. 认证模块

### 1.1 登录
```http
POST /auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "hashed_password"
}
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "user_id": 1,
    "username": "admin",
    "role": "admin",
    "permissions": {
      "see_cost": true
    }
  },
  "message": "登录成功"
}
```

### 1.2 登出
```http
POST /auth/logout
```

---

## 2. 价格市场模块

### 2.1 录入今日行情
```http
POST /market/prices
Content-Type: application/json

{
  "product_id": 5,
  "vendor_name": "沙钢",
  "price": 3900,
  "price_type": "taxed",  // taxed | bare
  "remark": "早盘价"
}
```

### 2.2 获取当日行情
```http
GET /market/prices?date=2026-01-23&product_id=5
```

**响应**：
```json
{
  "code": 200,
  "data": [
    {
      "id": 101,
      "product_name": "螺纹钢 φ20",
      "vendor_name": "沙钢",
      "price": 3900,
      "price_type": "taxed",
      "created_at": "2026-01-23T08:30:00+08:00"
    },
    {
      "vendor_name": "永钢",
      "price": 3880,
      "price_type": "taxed",
      "created_at": "2026-01-23T09:00:00+08:00"
    }
  ]
}
```

### 2.3 价格趋势图数据
```http
GET /market/prices/trend?product_id=5&days=7
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "product_name": "螺纹钢 φ20",
    "series": [
      {"date": "2026-01-17", "avg_price": 3850},
      {"date": "2026-01-18", "avg_price": 3870},
      ...
    ]
  }
}
```

---

## 3. 库存管理模块

### 3.1 拍照入库
```http
POST /inventory/upload
Content-Type: multipart/form-data

product_id: 5
quantity_pcs: 50
quantity_weight: 5.3
batch_cost: 3800
location_note: "院子大门左侧"
images[]: <file1.jpg>
images[]: <file2.jpg>
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "batch_id": 23,
    "uploaded_images": [
      "/uploads/inv_20260123_001.webp",
      "/uploads/inv_20260123_002.webp"
    ],
    "compressed_size": "1.2MB → 380KB"
  }
}
```

### 3.2 查询库存列表
```http
GET /inventory/list?product_id=5
```

**响应**：
```json
{
  "code": 200,
  "data": [
    {
      "product_id": 5,
      "product_name": "螺纹钢 φ20",
      "total_weight": 10.5,  // 总库存
      "locked_weight": 3.0,  // 锁定库存
      "available_weight": 7.5,  // 可售库存
      "batches": [
        {
          "batch_id": 21, 
          "batch_cost": 3800, 
          "quantity_weight": 5.0,
          "purchased_at": "2026-01-20T10:00:00+08:00"
        },
        {
          "batch_id": 23, 
          "batch_cost": 3900, 
          "quantity_weight": 5.5,
          "purchased_at": "2026-01-23T09:00:00+08:00"
        }
      ],
      "avg_cost": 3855,  // 加权平均成本
      "latest_image": "/uploads/inv_20260123_001.webp",
      "location_note": "院子大门左侧"
    }
  ]
}
```

### 3.3 获取库存历史照片
```http
GET /inventory/images/history?batch_id=23
```

### 3.4 更新库存照片
```http
POST /inventory/images/update
Content-Type: multipart/form-data

batch_id: 23
images[]: <new_photo.jpg>
location_note: "移至仓库内"
```

### 3.5 库存预警
```http
GET /inventory/alerts
```

**响应**：
```json
{
  "code": 200,
  "data": [
    {
      "product_name": "工字钢 14#",
      "available_weight": 1.2,
      "alert_threshold": 2.0,
      "status": "低于预警线"
    }
  ]
}
```

---

## 4. 报价系统

### 4.1 生成报价
```http
POST /quote/generate
Content-Type: application/json

{
  "product_id": 5,
  "quantity_weight": 3.0,
  "source_type": "own",  // own | peer
  "peer_id": null,       // 若调货则填写
  "peer_cost": null,     // 调货进价
  "tax_included": true,
  "shipping_fee": 200,
  "expected_profit": 800
}
```

**响应（老板）**：
```json
{
  "code": 200,
  "data": {
    "quote_id": 55,
    "suggested_price": 12800,
    "cost_breakdown": {
      "avg_cost": 3855,
      "subtotal_cost": 11565,
      "shipping_fee": 200,
      "total_cost": 11765,
      "profit": 1035,
      "profit_rate": 0.0808
    },
    "quote_pdf_url": "/quotes/quote_55.pdf"
  }
}
```

**响应（销售，`see_cost=false`）**：
```json
{
  "code": 200,
  "data": {
    "quote_id": 55,
    "suggested_price": 12800,
    "quote_pdf_url": "/quotes/quote_55.pdf"
    // 成本和利润字段被过滤
  }
}
```

### 4.2 确认成交（锁货）
```http
POST /quote/confirm
Content-Type: application/json

{
  "quote_id": 55,
  "customer_id": 12
}
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "order_id": 88,
    "order_no": "20260123-WK-001",
    "status": "locked",
    "lock_details": {
      "locked_batches": [21, 23],
      "locked_weight": 3.0
    }
  }
}
```

---

## 5. 订单系统

### 5.1 订单列表
```http
GET /orders?status=shipping&customer_id=12&page=1&size=20
```

### 5.2 订单详情
```http
GET /orders/88
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "order_id": 88,
    "order_no": "20260123-WK-001",
    "customer": {
      "id": 12,
      "company_name": "大同建设有限公司",
      "contact_name": "王工",
      "phone": "138****1234"
    },
    "status": "shipping",
    "items": [
      {
        "product_name": "螺纹钢 φ20",
        "quantity_weight": 3.0,
        "unit_price": 4267,
        "cost_price": 3855,  // 仅老板可见
        "subtotal": 12800
      }
    ],
    "total_amount": 12800,
    "paid_amount": 5000,
    "payment_history": [
      {
        "amount": 5000,
        "method": "transfer",
        "paid_at": "2026-01-23T14:00:00+08:00"
      }
    ],
    "driver": {
      "name": "小李",
      "phone": "139****5678",
      "collect_amount": 7800  // 司机代收剩余款
    }
  }
}
```

### 5.3 修改订单价格
```http
PATCH /orders/88/price
Content-Type: application/json

{
  "new_total_amount": 12500
}
```

### 5.4 取消订单
```http
POST /orders/88/cancel
Content-Type: application/json

{
  "reason": "客户临时反悔"
}
```

### 5.5 更新订单状态
```http
PATCH /orders/88/status
Content-Type: application/json

{
  "status": "shipped",  // locked → shipping → shipped → completed
  "driver_name": "小李",
  "driver_phone": "139****5678",
  "driver_collect": 7800
}
```

### 5.6 记录付款
```http
POST /orders/88/payments
Content-Type: application/json

{
  "amount": 5000,
  "payment_method": "transfer",
  "note": "客户转账"
}
```

---

## 6. 合同生成

### 6.1 生成合同PDF
```http
POST /contracts/generate
Content-Type: application/json

{
  "order_id": 88,
  "delivery_date": "2026-01-25",
  "terms": "按国标GB1499-2018执行..."
}
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "contract_id": 45,
    "contract_no": "20260123-大同-001",
    "pdf_url": "/contracts/contract_45.pdf",
    "file_size": "1.5MB"
  }
}
```

### 6.2 下载/打印合同
```http
GET /contracts/45/download
```

---

## 7. 财务结算

### 7.1 应收账款列表
```http
GET /finance/receivables?overdue_days=30
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "total_receivable": 150000,
    "breakdown": {
      "0-30days": 50000,
      "30-60days": 70000,
      "60plus_days": 30000
    },
    "customers": [
      {
        "customer_id": 12,
        "company_name": "大同建设",
        "total_owed": 7800,
        "overdue_days": 5,
        "reminder_count": 1,
        "orders": [88]
      }
    ]
  }
}
```

### 7.2 记录催款
```http
POST /finance/reminders
Content-Type: application/json

{
  "customer_id": 12,
  "note": "电话催款"
}
```

### 7.3 应付账款（同行）
```http
GET /finance/payables?peer_id=5
```

### 7.4 标记已付款
```http
POST /finance/payables/mark_paid
Content-Type: application/json

{
  "peer_id": 5,
  "order_ids": [88, 92],
  "amount": 52300,
  "paid_at": "2026-01-31T10:00:00+08:00"
}
```

---

## 8. 同行对账

### 8.1 生成对账链接
```http
POST /reconciliation/generate
Content-Type: application/json

{
  "peer_id": 5,
  "start_date": "2026-01-01",
  "end_date": "2026-01-31"
}
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "link_id": 33,
    "token": "abc123xyz789",
    "share_url": "http://192.168.1.100:8080/reconcile/abc123xyz789",
    "total_amount": 52300,
    "order_count": 5,
    "expires_at": "2026-02-07T23:59:59+08:00"
  }
}
```

### 8.2 访问对账链接（只读）
```http
GET /reconcile/{token}
```

### 8.3 对账详情
```http
GET /reconciliation/33/details
```

---

## 9. 客户管理

### 9.1 客户列表
```http
GET /customers?keyword=王
```

### 9.2 客户详情
```http
GET /customers/12
```

### 9.3 新增客户
```http
POST /customers
Content-Type: application/json

{
  "company_name": "新客户建筑公司",
  "legal_person": "张三",
  "contact_name": "李四",
  "phone": "138****9999",
  "bank_account": "622848********1234",
  "address": "大同市平城区XX街道"
}
```

### 9.4 更新客户信息
```http
PATCH /customers/12
Content-Type: application/json

{
  "phone": "139****0000"
}
```

---

## 10. 系统配置

### 10.1 获取配置
```http
GET /settings
```

**响应**：
```json
{
  "code": 200,
  "data": {
    "default_tax_rate": 0.13,
    "image_retention_days": 180,
    "sales_see_profit": false,
    "cost_calculation_method": "weighted_average"
  }
}
```

### 10.2 更新配置（仅admin）
```http
PUT /settings
Content-Type: application/json

{
  "sales_see_profit": true
}
```

---

## 通用错误响应格式

```json
{
  "code": 400,
  "message": "参数product_id不能为空",
  "details": {
    "field": "product_id",
    "error": "required_field_missing"
  }
}
```
