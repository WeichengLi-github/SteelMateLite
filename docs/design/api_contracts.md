# SteelMate v2 API 接口契约

## 1. 基础规范
- **Content-Type**: `application/json`
- **通用响应格式**:
```json
{
  "code": 200,
  "message": "success",
  "data": { ... }
}
```

## 2. 库存管理 (Stock Module)
### 2.1 拍照入库 (POST /api/v1/stock/in)
- **核心逻辑**：
    1. 前端先调用文件接口上传图片，获取 `tempPath`。
    2. 提交入库请求，后端将图片从临时目录移至正式目录。
    3. 创建 `StockBatch`。理重仅作为前端交互辅助，后端仅记录 `actual_weight`。

## 3. 报价管理 (Quote Module)
### 3.1 创建组合报价 (POST /api/v1/quotes)
- **多源处理**：
    - 前端提交 `SourcingAllocation` 列表。
    - 后端计算逻辑：
        - `TotalCost = SUM(AllocatedWeight * CostPrice)`
        - `AverageCost = TotalCost / TotalWeight`
        - `SuggestedPrice = AverageCost * (1 + MarginRate)`
- **数据快照**：报价单项必须固化当时的 `cost_price` 和 `unit_price`。

## 4. 文件存储 (File Module)
### 4.1 预上传图片 (POST /api/v1/files/upload)
- **说明**：为了流畅度，采用先上传图片获取路径，再提交业务表单的模式。
