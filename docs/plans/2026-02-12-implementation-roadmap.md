# SteelMate v2 实施路线图 (Implementation Roadmap)

## 阶段 1：基础架构 (Infrastructure) - [已完成]
- [x] 多模块 Maven 骨架搭建。
- [x] 核心设计文档与领域模型定义。
- [x] 多环境存储抽象 (MySQL/SQLite, MinIO/Local)。
- [x] 数据库自动迁移底座 (Flyway)。

## 阶段 2：基础档案与入库 (Master Data & Stock-In)
- **后端**：实现 `ProductStandard` (含理重算法) 和 `Peer` (同行档案) 的 CRUD。
- **核心逻辑**：实现 `executeStockIn`。处理“实重缺失则用理重”的 fallback 逻辑。
- **联调点**：图片上传接口，返回路径供表单提交。

## 阶段 3：报价引擎与组合货源 (The Brain)
- **后端**：实现 `Quote` 模型及 `SourcingAllocation` 算法。
- **挑战**：处理多来源的成本加权计算，确保含税/去税后的利润显示准确。
- **前端 (Vue)**：开发“组合货源 Tab”，实现实时成本预览。

## 阶段 4：订单与状态机 (Order Life Cycle)
- **核心逻辑**：实现“报价转订单”触发的 `StockBatch.lock()` 乐观锁扣减。
- **状态流转**：草稿 -> 已发送 -> 已成交(锁货) -> 已发货(核销) -> 已完成。

## 阶段 5：合同自动化与对账 (Output & Finance)
- **PDF生成**：集成 Thymeleaf 和 OpenHTMLToPDF，实现合同一键生成。
- **对账中心**：根据 `PeerID` 汇总调货流水，生成带 Token 的只读对账链接。

## 阶段 6：视觉闭环 (Visual Loop)
- **流程**：发货核销后触发前端推送。
- **实现**：更新 `StockBatch.latest_image_path`，历史照片归档。

---

## 🚀 开启新 Session 的指令
当你重新开启对话时，请粘贴以下内容给 AI：
> "加载 D:/project/temp/steelmate-v2/docs/design/ 下的所有文档。我正在按照 implementation-roadmap.md 进行开发，目前准备开始 [阶段名称]。请根据文档中的领域模型和 API 契约开始编写代码。"
