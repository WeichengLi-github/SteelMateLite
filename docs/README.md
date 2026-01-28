# SteelMate Lite 开发文档总览

> **微型钢材贸易管理系统** - 移动端优先，极简高效，专为1老板+1销售团队设计

---

## 📚 文档结构

本项目包含完整的开发规范文档，确保任何智能开发工具都能无偏差实现系统。请按以下顺序阅读：

### 🎯 第一步：理解业务
1. **[业务流程梳理](./business_flow.md)** ⭐ **必读**
   - 完整的业务流程图（从早晨录入行情到月底对账）
   - 9个关键业务节点详解
   - 用户确认的17条业务规则

### 📋 第二步:需求设计
2. **[产品需求文档 PRD](./PRD.md)** ⭐ **必读**
   - 7大核心模块功能详述
   - 每个模块的业务规则(BR-XXX-001)
   - 用户故事与验收标准

3. **[实施计划](./implementation_plan.md)**
   - 整体技术方案与分阶段交付
   - 各模块实现要点

### 🏗️ 第三步：技术设计
4. **[技术规范](./tech_spec.md)**
   - 系统架构图（Mermaid）
   - 技术栈选型说明
   - 关键技术点概述

5. **[数据库设计](./database_design.md)** ⭐ **必读**
   - ER关系图
   - 12张核心表的完整字段定义
   - 索引与业务规则

6. **[API接口规范](./API_spec.md)** ⭐ **必读**
   - 30+ RESTful API端点定义
   - 请求/响应示例
   - 错误码规范

7. **[UI/UX设计规范](./UI_UX_spec.md)**
   - 色彩系统与字体规范
   - 核心页面Wireframe
   - 交互动画标准

### 💻 第四步：编码实现
8. **[编码标准](./coding_standards.md)**
   - Go后端编码规范
   - Vue前端编码规范
   - 测试与Git工作流

9. **[任务清单](./task.md)**
   - 分5阶段的详细任务列表
   - 开发进度追踪

---

## 🚀 快速开始

### 前置条件
- **后端**: Go 1.21+, SQLite3
- **前端**: Node.js 18+, Vite 5+
- **工具**: Git, Postman/Insomnia (API测试)

### 初始化项目
```bash
# 1. 创建项目目录
mkdir steelmate-lite && cd steelmate-lite

# 2. 初始化Go模块
go mod init github.com/yourusername/steelmate-lite

# 3. 克隆前端模板
npm create vite@latest frontend -- --template vue

# 4. 安装依赖
cd frontend && npm install vant @vant/auto-import-resolver
```

### 第一个任务：搭建基础架构
参考 [task.md](./task.md) 第一阶段任务：
1. 创建项目结构（按 [coding_standards.md](./coding_standards.md) 定义）
2. 配置SQLite数据库（按 [database_design.md](./database_design.md) 建表）
3. 实现简单的健康检查API (`/api/health`)

---

## 🔑 核心业务规则速查

| 场景 | 关键规则 | 参考文档 |
|------|----------|----------|
| **库存成本** | 采用加权平均成本法 | PRD § 2.2 |
| **价格录入** | 支持含税/裸价，保留历史 | business_flow.md § 1 |
| **订单状态** | 待确认→锁货→发货→收款→完成 | PRD § 4.2 |
| **权限控制** | 老板开关决定销售是否可见利润 | API_spec.md § 4.1 |
| **图片存储** | 压缩为WebP，历史保留180天 | database_design.md § 4 |
| **合同生成** | 自动填充客户档案，手动盖章 | PRD § 5 |

---

## 📊 数据库快速参考

### 核心表关系
```
products (规格)
  ├── price_history (价格历史)
  ├── inventory_batches (库存批次)
  │   └── inventory_images (库存照片)
  └── order_items (订单明细)

customers (客户)
  └── orders (订单)
      ├── payments (付款记录)
      └── contracts (合同)

peers (同行)
  ├── orders (调货订单)
  └── reconciliation_links (对账链接)
```

详见 [database_design.md](./database_design.md)

---

## 🎨 UI组件速查

### 移动端核心页面
| 页面 | 路由 | 主要组件 |
|------|------|----------|
| 工作台 | `/` | Dashboard.vue |
| 视觉库存 | `/inventory` | Inventory.vue, ImageUploader.vue |
| 超级报价 | `/quote` | Quote.vue, PriceCalculator.vue |
| 订单列表 | `/orders` | OrderList.vue, OrderStatus.vue |
| 合同预览 | `/contract/:id` | ContractPreview.vue |

详见 [UI_UX_spec.md](./UI_UX_spec.md) § 4

---

## ✅ 验收标准

开发完成后，请使用以下检查清单：

### 功能验收
- [ ] 老板可录入今日行情，支持含税/裸价切换
- [ ] 拍照入库，图片自动压缩为WebP
- [ ] 同一规格多批次进货，报价时显示加权平均成本
- [ ] 生成报价单，销售账号看不到成本
- [ ] 锁货后库存实时扣减，取消订单自动释放
- [ ] 生成合同PDF，自动填充客户信息
- [ ] 部分付款记录完整，欠款看板按账龄分组
- [ ] 同行对账链接正常访问，7天后过期

### 性能验收
- [ ] 首页加载 < 2秒（局域网）
- [ ] 图片上传 5张 < 10秒（含压缩）
- [ ] 订单列表分页，单页20条
- [ ] 数据库查询有索引覆盖

### 安全验收
- [ ] 未登录访问API返回401
- [ ] 销售访问成本接口返回403
- [ ] 文件上传验证MIME类型和大小
- [ ] SQL查询使用参数化，无注入风险

---

## 🔧 常见问题

### Q1: 如何处理同一规格的多批次成本？
**A**: 使用加权平均成本法。详见 `database_design.md` § 3 和 `PRD.md` § 2.2

### Q2: 销售能否调整订单价格？
**A**: 可以。锁货后仍允许修改价格，系统实时重算利润。详见 `PRD.md` § 4.3 BR-ORD-003

### Q3: 对账链接如何确保安全？
**A**: 生成随机Token（UUID），7天后自动过期。详见 `database_design.md` § 11

### Q4: 历史照片如何清理？
**A**: 默认保留180天，超期物理文件删除但数据库记录保留。详见 `PRD.md` 附录A

---

## 📞 联系与支持

如对文档有疑问，请优先查阅：
1. **业务问题** → [business_flow.md](./business_flow.md)
2. **技术问题** → [tech_spec.md](./tech_spec.md)
3. **API问题** → [API_spec.md](./API_spec.md)

---

## 📝 版本信息

- **文档版本**: v1.0
- **最后更新**: 2026-01-23
- **目标交付**: 局域网Web应用（Go + Vue + SQLite）

---

## 🎯 核心设计原则回顾

1. **移动端优先** - 老板和销售主要用手机操作
2. **拍照管理** - 用图片解决位置混乱问题
3. **批次成本** - 加权平均，利润透明
4. **权限分离** - 老板控制销售可见范围
5. **局域网部署** - 零成本，老板电脑做服务器
6. **预留扩展** - 方案B（多商户）接口预留

开始开发前，请确保已**完整阅读**：
- ✅ [business_flow.md](./business_flow.md)
- ✅ [PRD.md](./PRD.md)
- ✅ [database_design.md](./database_design.md)
- ✅ [API_spec.md](./API_spec.md)

祝开发顺利！🚀
