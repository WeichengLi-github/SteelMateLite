# SteelMate v2 前后端联调 API 清单

## 1. 基础档案模块
| 接口描述 | 方法 | 路径 | 说明 |
| :--- | :--- | :--- | :--- |
| 获取客户列表 | GET | `/api/v1/customers` | 支持分页和搜索 |
| 保存/更新客户 | POST | `/api/v1/customers` | 含税号、开户行等详细字段 |
| 获取产品规格 | GET | `/api/v1/products` | 用于入库/报价下拉选择 |
| 获取同行档案 | GET | `/api/v1/peers` | 用于同行调货选择 |

## 2. 库存管理模块
| 接口描述 | 方法 | 路径 | 说明 |
| :--- | :--- | :--- | :--- |
| 拍照入库 | POST | `/api/v1/stock/in` | 传临时图片路径、价格三要素、重量 |
| 获取批次详情 | GET | `/api/v1/stock/batches/{id}` | 含入库照片及成本信息 |

## 3. 交易流程模块
| 接口描述 | 方法 | 路径 | 说明 |
| :--- | :--- | :--- | :--- |
| 创建报价单 | POST | `/api/v1/quotes` | 含组合货源(库存/调货/直发)分摊 |
| 报价转订单 | POST | `/api/v1/orders/convert/{quoteId}` | 触发原子锁定库存 |
| 确认发货 | POST | `/api/v1/orders/ship/{orderId}` | 物理核销并触发理货任务 |

## 4. 导出与对账
| 接口描述 | 方法 | 路径 | 说明 |
| :--- | :--- | :--- | :--- |
| 导出报价单PDF | POST | `/api/v1/export/quote/{id}` | 返回 PDF 下载 URL |
| 导出合同PDF | POST | `/api/v1/export/contract/{id}` | 返回 PDF 下载 URL |
| 生成对账外链 | POST | `/api/v1/reconciliation/share/{peerId}` | 返回免登录 UUID 链接 |

## 5. 存储中心
| 接口描述 | 方法 | 路径 | 说明 |
| :--- | :--- | :--- | :--- |
| 预上传图片 | POST | `/api/v1/files/upload` | 返回 tempPath 用于业务提交 |
