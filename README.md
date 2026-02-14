# SteelMate Plus (V2 Java版)

SteelMate Plus 是一款专为钢材行业设计的智能化进存销管理系统，是对原 Go 版本的全面 Java 化升级与 UI 重构。

## 🚀 项目概览

本项目采用前后端分离架构，旨在提供高效的库存管理、智能化的报价逻辑以及便捷的订单流转体验。

### 核心功能
- **智能仪表盘**：实时展示库存总重、库存总值及最近动态。
- **超级报价单**：支持多种货源分配逻辑（自有库存、同行调货、工厂直发），内置利润算法。
- **自动化库存**：批次化管理，支持理货任务与库存图片动态关联。
- **基础数据管理**：客户、产品规格、同行信息的全生命周期管理。
- **单据生成**：支持报价单与合同的 PDF 自动化生成。

## 🛠️ 技术栈

### 后端 (Java)
- **核心框架**: Spring Boot 3.x
- **持久层**: MyBatis-Plus
- **数据库**: MySQL 8.x
- **构建工具**: Maven
- **文档渲染**: IText7 (PDF 生成)

### 前端 (Mobile)
- **框架**: Vue 3 (Composition API)
- **组件库**: Vant UI 4
- **构建工具**: Vite
- **状态管理**: Reactive Store (Pinia/Reactive)
- **样式**: Vanilla CSS + HSL 现代配色

## 📦 快速开始

### 1. 环境准备
- JDK 17+
- MySQL 8.0+
- Node.js 18+

### 2. 后端部署
1. 导入项目根目录下的 Maven 配置。
2. 在 `steelmate-admin-api/src/main/resources/application-dev.yml` 中配置您的数据库连接。
3. 运行 `com.steelmate.admin.SteelMateApplication` 启动服务。

### 3. 前端部署
1. 进入 `steelmate-mobile-ui` 目录。
2. 安装依赖：`npm install`
3. 启动开发服务器：`npm run dev`

## 📂 项目结构
- `steelmate-domain`: 领域模型与核心业务规则。
- `steelmate-application`: 应用层逻辑与服务编排。
- `steelmate-infra`: 基础设施层（Mapper, Entity, External API）。
- `steelmate-admin-api`: RESTful API 适配器与控制器。
- `steelmate-mobile-ui`: Vue3 移动端前端源码。

## 📝 开源协议
本项目遵循 MIT 协议。
