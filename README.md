# SteelMate Lite

微型钢材贸易智能管理系统

## 快速启动

```bash
# 后端
go build -o steelmate-lite.exe ./cmd/server
./steelmate-lite.exe

# 前端
cd frontend
npm install
npm run dev
```

## 访问地址
- 移动端：http://localhost:5173/
- 管理后台：http://localhost:5173/admin

## 技术栈
- 后端：Go + Gin + GORM + SQLite
- 前端：Vue 3 + Vant (移动端) + Element Plus (PC端)

## 功能模块
- 📦 库存管理（拍照入库、批次管理）
- 💰 智能报价（多产品、自动成本计算）
- 📋 订单管理（状态流转、发货闭环）
- 👥 客户管理（完整企业信息）
- 📄 合同生成（自动填充客户信息）
- 💵 财务管理（收款记录、未收款查询）
