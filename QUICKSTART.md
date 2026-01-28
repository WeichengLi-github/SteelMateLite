# SteelMate Lite 快速启动指南

## 🚀 快速开始

### 1. 环境检查
```bash
go version  # 需要 Go 1.21+
```

### 2. 安装依赖
```bash
cd d:\project\Go
go mod download
```

### 3. 启动服务
```bash
go run cmd/server/main.go
```

预期输出：
```
=================================
  SteelMate Lite 启动中...
=================================
📁 数据库路径: ./steelmate.db
📂 上传目录: ./uploads

🔄 初始化数据库...
✅ 数据库初始化成功

🔄 配置API路由...
✅ 路由配置完成

🚀 服务器启动于 :8080
=================================
```

---

## 🧪 验证测试

### 测试1：查看预置的钢材规格
```bash
curl http://localhost:8080/api/products
```

**预期响应**：返回26种预置规格（螺纹钢、工字钢、槽钢、镀锌管）

### 测试2：录入今日行情
```bash
curl -X POST http://localhost:8080/api/market/prices \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 1,
    "vendor_name": "沙钢",
    "price": 3900,
    "price_type": "taxed",
    "remark": "早盘价"
  }'
```

### 测试3：生成报价
```bash
curl -X POST http://localhost:8080/api/quote/generate \
  -H "Content-Type: application/json" \
  -H "X-User-Role: admin" \
  -d '{
    "product_id": 1,
    "quantity": 3.0,
    "source_type": "own",
    "tax_included": true,
    "shipping_fee": 200
  }'
```

**注意**：首次运行会提示"no inventory available"，需要先入库。

---

## 📋 完整测试流程

### 步骤1：创建客户
```bash
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{
    "company_name": "测试建筑公司",
    "contact_name": "张三",
    "phone": "13800138000"
  }'
```

### 步骤2：模拟入库（暂时跳过图片上传）
需要使用Postman或类似工具处理multipart/form-data

### 步骤3：生成报价并确认成交
参考测试3

---

## 🔧 常见问题

### Q1: 启动时报错 "go: cannot find module"
**解决**：运行 `go mod tidy`

### Q2: 数据库文件在哪里？
**答案**：项目根目录的 `steelmate.db`（首次运行自动创建）

### Q3: 如何重置数据库？
```bash
# 删除数据库文件，重启服务会自动重建
rm steelmate.db
go run cmd/server/main.go
```

### Q4: 图片上传失败
**检查**：确保 `uploads/images/` 目录存在且有写权限

---

## 📚 更多文档

- **API完整文档**：`docs/API_spec.md`
- **开发指南**：`docs/DEV_GUIDE.md`
- **开发进度**：`docs/PROGRESS.md`
- **任务清单**：`docs/task.md`

---

## 🎯 下一步

1. 使用Postman测试完整业务流程
2. 查看 `docs/PROGRESS.md` 了解待实现功能
3. 参考 `docs/DEV_GUIDE.md` 继续开发
