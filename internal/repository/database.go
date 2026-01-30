package repository

import (
	"github.com/glebarez/sqlite"
	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// InitDB 初始化数据库连接并自动迁移表结构
// 参考文档：docs/database_design.md
// 开发规范：所有表结构必须与设计文档严格一致
func InitDB(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 开启 WAL 模式以支持更高并发 (解决 SQLITE_BUSY)
	db.Exec("PRAGMA journal_mode=WAL;")
	// 设置 busy timeout 为 5 秒
	db.Exec("PRAGMA busy_timeout=5000;")

	// TODO: 自动迁移所有表
	// 注意：生产环境建议使用显式迁移脚本
	err = db.AutoMigrate(
		&model.Product{},
		&model.PriceHistory{},
		&model.InventoryBatch{},
		&model.InventoryImage{},
		&model.Customer{},
		&model.Peer{},
		&model.Order{},
		&model.OrderItem{},
		&model.Payment{},
		&model.ReconciliationLink{},
		&model.Vendor{},           // 供应商
		&model.DailyMarketPrice{}, // 每日行情价格
		&model.VendorPriceSheet{}, // 供应商报价单（新增）
		&model.VendorItem{},       // 供应商货源条目（新增）
	)
	if err != nil {
		return nil, err
	}

	// 预置常用钢材规格数据
	if err := seedProducts(db); err != nil {
		return nil, err
	}

	return db, nil
}
