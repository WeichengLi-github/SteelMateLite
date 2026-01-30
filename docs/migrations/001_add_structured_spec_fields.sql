-- Migration: Add structured spec fields to products table
-- Date: 2026-01-30
-- Description: 添加 Category、StandardSize、Thickness、Attributes 结构化字段

-- 添加新列到 products 表
ALTER TABLE products ADD COLUMN category VARCHAR(50);
ALTER TABLE products ADD COLUMN standard_size VARCHAR(20);
ALTER TABLE products ADD COLUMN thickness REAL DEFAULT 0;
ALTER TABLE products ADD COLUMN attributes TEXT;

-- 创建索引以提升匹配查询性能
CREATE INDEX IF NOT EXISTS idx_products_category ON products(category);
CREATE INDEX IF NOT EXISTS idx_products_standard_size ON products(standard_size);

-- 添加新列到 order_items 表（用于规格调价功能）
ALTER TABLE order_items ADD COLUMN deal_price REAL DEFAULT 0;
ALTER TABLE order_items ADD COLUMN display_spec VARCHAR(100);

-- 更新现有数据：从 Spec 字段解析并填充结构化字段
-- 示例：镀锌管品类
UPDATE products 
SET category = 'galvanized_pipe'
WHERE name LIKE '%镀锌%' OR name LIKE '%镀锌管%';

UPDATE products 
SET category = 'welded_pipe'
WHERE name LIKE '%焊管%';

UPDATE products 
SET category = 'angle_steel'
WHERE name LIKE '%角钢%';

-- 注意：StandardSize 和 Thickness 需要通过应用程序逻辑填充
-- 建议运行数据迁移脚本来批量更新现有数据
