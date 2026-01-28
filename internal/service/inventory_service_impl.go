package service

import (
	"errors"

	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// InventoryServiceImpl 库存服务实现
type InventoryServiceImpl struct {
	db *gorm.DB
}

// NewInventoryService 创建库存服务实例
func NewInventoryService(db *gorm.DB) InventoryService {
	return &InventoryServiceImpl{db: db}
}

// CalculateWeightedAverageCost 计算加权平均成本
// 核心业务规则：docs/PRD.md § 2.2 BR-INV-002
// 公式：∑(批次成本 × 批次数量) / ∑批次数量
func (s *InventoryServiceImpl) CalculateWeightedAverageCost(productID int) (float64, error) {
	var batches []model.InventoryBatch

	// 查询该产品的所有批次(排除已完全售出的批次)
	err := s.db.Where("product_id = ? AND quantity_weight > 0", productID).
		Find(&batches).Error
	if err != nil {
		return 0, err
	}

	if len(batches) == 0 {
		return 0, errors.New("no inventory available for this product")
	}

	var totalCost, totalWeight float64
	for _, batch := range batches {
		totalCost += batch.BatchCost * batch.QuantityWeight
		totalWeight += batch.QuantityWeight
	}

	if totalWeight == 0 {
		return 0, errors.New("total weight is zero")
	}

	return totalCost / totalWeight, nil
}

// LockInventory 锁定库存（订单确认时调用）
// 算法：先进先出（FIFO），优先从最早批次扣减
func (s *InventoryServiceImpl) LockInventory(productID int, quantity float64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var batches []model.InventoryBatch

		// 按进货时间升序查询可用批次
		err := tx.Where("product_id = ? AND quantity_weight > locked_weight", productID).
			Order("purchased_at ASC").
			Find(&batches).Error
		if err != nil {
			return err
		}

		// 检查总可用库存是否足够
		var totalAvailable float64
		for _, batch := range batches {
			totalAvailable += batch.AvailableWeight()
		}
		if totalAvailable < quantity {
			return errors.New("库存不足，无法锁定，请补货或选择调货")
		}

		// 按FIFO原则锁定库存
		remaining := quantity
		for i := range batches {
			if remaining <= 0 {
				break
			}

			available := batches[i].AvailableWeight()
			if available <= 0 {
				continue
			}

			lockAmount := remaining
			if lockAmount > available {
				lockAmount = available
			}

			batches[i].LockedWeight += lockAmount
			remaining -= lockAmount

			// 更新数据库
			if err := tx.Save(&batches[i]).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// ReleaseInventory 释放库存（订单取消时调用）
func (s *InventoryServiceImpl) ReleaseInventory(productID int, quantity float64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var batches []model.InventoryBatch

		// 按进货时间升序查询有锁定库存的批次
		err := tx.Where("product_id = ? AND locked_weight > 0", productID).
			Order("purchased_at ASC").
			Find(&batches).Error
		if err != nil {
			return err
		}

		// 按FIFO原则释放库存
		remaining := quantity
		for i := range batches {
			if remaining <= 0 {
				break
			}

			if batches[i].LockedWeight <= 0 {
				continue
			}

			releaseAmount := remaining
			if releaseAmount > batches[i].LockedWeight {
				releaseAmount = batches[i].LockedWeight
			}

			batches[i].LockedWeight -= releaseAmount
			remaining -= releaseAmount

			// 更新数据库
			if err := tx.Save(&batches[i]).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetInventoryByProduct 获取某产品的所有批次
func (s *InventoryServiceImpl) GetInventoryByProduct(productID int) ([]model.InventoryBatch, error) {
	var batches []model.InventoryBatch

	err := s.db.Where("product_id = ?", productID).
		Preload("Product").
		Preload("Images", "is_latest = ?", true). // 只加载最新图片
		Order("purchased_at DESC").
		Find(&batches).Error

	return batches, err
}

// GetAllInventory 获取所有库存批次
func (s *InventoryServiceImpl) GetAllInventory() ([]model.InventoryBatch, error) {
	var batches []model.InventoryBatch

	err := s.db.Preload("Product").
		Preload("Images", "is_latest = ?", true).
		Order("product_id, purchased_at DESC").
		Find(&batches).Error

	return batches, err
}
