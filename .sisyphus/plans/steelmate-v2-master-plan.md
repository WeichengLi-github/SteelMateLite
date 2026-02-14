# SteelMate v2 全模块执行计划 (Master Plan)

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.
> **Universal Rule: ZERO HUMAN INTERVENTION.** All verification must be performed by the agent using tools.

## TL;DR

> **Quick Summary**: 重构微型钢材经销商管理系统。采用 Java 21 + Spring Boot 3 + Vue 3 + Vant UI，实现视觉化库存、组合货源报价及自动化合同/长图导出。
> 
> **Deliverables**:
> - 后端：支持 MySQL/SQLite 切换的 Java 多模块工程。
> - 前端：移动优先的 Vue 3 生产力工具。
> - 输出：PDF 合同、长图报价单、同行对账外链。
> 
> **Estimated Effort**: Large
> **Parallel Execution**: YES - 3 waves
> **Critical Path**: Core Domain Models → State Machine & Locking → Composite Quoting UI

---

## Context

### Original Request
用户希望重构现有的钢铁经销商系统，解决代码混乱问题。核心需求包括：货物管理、进出售价格管理、合同生成、同行调货。

### Interview Summary
**Key Decisions**:
- **Storage**: SQLite (dev/local) & MySQL (prod) switchable via Flyway. MinIO for image storage.
- **Inventory**: Scheme A (Strict Batch). Every stock-in creates a batch with photos.
- **Sourcing**: Composite Sourcing (Stock + Peer + Direct). One quote item can split across sources.
- **State Machine**: Quote → Order (Lock) → Shipping (Settle) → Visual Check Task.
- **Frontend**: Visual Gallery (filtered by product). Long image share for WeChat.
- **Operations**: Fresh start (no migration), stable network, single-user/high-trust.

### Metis Review
**Identified Gaps** (addressed):
- **Concurrency**: User confirmed single-user focus; basic optimistic locking sufficient.
- **Edge Cases**: Default to full fulfillment; returns handled offline in MVP.
- **Connectivity**: Warehouse has stable signal; online-first architecture validated.

---

## Work Objectives

### Core Objective
建立一个稳定、透明且视觉化的钢材分销系统，帮助老板在手机上快速完成“查货、报价、锁货、签合同、理货”的交易全链路。

### Concrete Deliverables
- `steelmate-v2` Java Multi-module Backend
- `steelmate-mobile-ui` Vue 3 + Vant Frontend
- SQLite/MySQL schema via Flyway
- PDF & Long Image Export modules

### Must NOT Have (Guardrails)
- NO complex ERP features (Payroll, HR, Fixed Assets).
- NO offline database sync (assume stable network).
- NO multi-tenant support.
- NO machine learning for pricing (manual control only).

---

## Verification Strategy

### Universal Rule: Zero Human Intervention
Agent must use Playwright (UI), Bash/curl (API), and interactive_bash (DB/Logs) to verify ALL tasks. No manual visual confirmation by the user is required.

### Test Decision
- **Infrastructure exists**: YES (Maven, Vite).
- **Automated tests**: YES (Agent-Executed QA Scenarios).
- **Framework**: JUnit 5 (Backend), Playwright (Frontend/E2E).

### Agent-Executed QA Scenarios

| Type | Tool | How Agent Verifies |
|------|------|-------------------|
| **API** | Bash (curl) | Call REST endpoints, assert status 200 and Result.code 200. |
| **Frontend** | Playwright | Navigate to pages, fill forms, click buttons, assert DOM elements visible. |
| **Business** | Bash (sqlite3) | Check database state after stock/order operations. |

---

## Execution Strategy

### Parallel Execution Waves

Wave 1 (Foundation):
├── Task 1: Initialize Multi-module Backend & Flyway
└── Task 2: Initialize Vue 3 + Vant Frontend & API Client

Wave 2 (Master Data & Stock):
├── Task 3: Customer & Product CRUD (API + UI)
└── Task 4: Visual Stock-In Flow (API + Camera UI)

Wave 3 (The Brain):
├── Task 5: Composite Quoting Engine (Weighted Average Cost logic)
└── Task 6: Order State Machine & Stock Locking

Wave 4 (Outputs):
├── Task 7: PDF/Long Image Export (IText7/html2canvas)
└── Task 8: Peer Reconciliation Link

---

## TODOs

### Wave 1: Foundation

- [x] 1. Initialize Backend Infrastructure
  - **What to do**: Verify Maven pom.xml, Spring profiles (mysql/sqlite), Flyway scripts V1-V3.
  - **Recommended Agent**: `unspecified-low`
  - **Verification**: `mvn clean install` -> BUILD SUCCESS. `ls steelmate-infra/src/main/resources/db/migration` -> V1, V2, V3 scripts present.
  - **Status**: Completed by Sisyphus in bg_1f6ebfac.

- [x] 2. Initialize Frontend Foundation
  - **What to do**: Verify Vite config, Vant UI integration, Axios interceptor for Result wrapper.
  - **Recommended Agent**: `visual-engineering`
  - **Verification**: `npm run build` -> Success. Playwright test: `page.goto('http://localhost:3000')` -> Title "SteelMate 2.0" visible.
  - **Status**: Completed by Sisyphus in bg_d18a44a5.

### Wave 2: Master Data & Stock

- [x] 3. Implement Master Data (Customer/Product/Peer)
  - **What to do**: CRUD for detailed Customer (Tax, Bank), Product (Theoretical Weight), Peer.
  - **Verification**: 
    - API: `POST /api/v1/customers` -> 200. 
    - UI: Playwright fills company name "Test Corp" -> Save -> Table contains "Test Corp".
  - **Status**: Completed by Sisyphus in bg_10885456.

- [x] 4. Visual Stock-In Module
  - **What to do**: API for `executeStockIn` (Actual weight fallback to Theoretical). UI with `van-uploader` and Price三要素 inputs.
  - **Verification**: 
    - Playwright: Navigate to Stock-In -> Select Product -> Fill Bare Price, Tax Rate -> Upload dummy file -> Click Submit -> Toast "Success".
    - DB: `SELECT * FROM stock_batch WHERE actual_weight IS NOT NULL`.
  - **Status**: Completed by Sisyphus in bg_edd4a592.

### Wave 3: Transaction Brain

- [ ] 5. Composite Sourcing & Quoting UI
  - **What to do**: Frontend Tab-based sourcing (Stock/Peer/Direct). Backend `calculateCompositePrice` implementation.
  - **Verification**: 
    - UI: Select product φ20 -> Add 10t -> Select 5t from Batch A, 5t from Peer B -> Assert Weighted Average Cost in UI equals expected math.

- [ ] 6. Order State Machine & Locking
  - **What to do**: `convertQuoteToOrder` atomic transaction. `StockBatch.lock()` logic verification.
  - **Verification**:
    - API: Call convert endpoint -> Check `orders` table status='LOCKED' -> Check `stock_batch.locked_weight` increased.

### Wave 4: Outputs & Closing the Loop

- [ ] 7. Document Export (PDF & Long Image)
  - **What to do**: Integrate IText7 for PDF. Implement long image rendering in UI.
  - **Verification**: 
    - API: `POST /api/v1/export/quote/{id}` -> Returns valid URL.
    - Evidence: Screenshot of generated PDF preview in browser.

- [ ] 8. Visual Loop: Shipment & Re-stock-photo task
  - **What to do**: `confirmShipment` logic -> physical deduction. UI Task list for re-taking batch photos.
  - **Verification**:
    - Scenario: Order SHIPPED -> Check `inventory_check_task` table has new entry.
    - Scenario: UI Task List -> Click task -> Upload new photo -> Task DONE.

---

## Success Criteria

### Final Checklist
- [ ] All 8 tasks COMPLETED.
- [ ] Zero human intervention required during E2E verification.
- [ ] Backend building 100% on Java 21.
- [ ] Mobile UI responsive on 375px viewport.
- [ ] Flyway migrations match domain requirements.
