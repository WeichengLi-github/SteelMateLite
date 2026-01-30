package repository

import (
	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// VendorPriceSheetRepository 供应商报价单数据访问层
type VendorPriceSheetRepository struct {
	db *gorm.DB
}

// NewVendorPriceSheetRepository 创建报价单仓库实例
func NewVendorPriceSheetRepository(db *gorm.DB) *VendorPriceSheetRepository {
	return &VendorPriceSheetRepository{db: db}
}

// Create 创建报价单
func (r *VendorPriceSheetRepository) Create(sheet *model.VendorPriceSheet) error {
	return r.db.Create(sheet).Error
}

// GetByID 根据ID获取报价单
func (r *VendorPriceSheetRepository) GetByID(id int) (*model.VendorPriceSheet, error) {
	var sheet model.VendorPriceSheet
	err := r.db.Preload("Vendor").
		Preload("Items").
		Preload("Items.Product").
		First(&sheet, id).Error
	if err != nil {
		return nil, err
	}
	return &sheet, nil
}

// GetByVendorID 根据供应商ID获取报价单列表
func (r *VendorPriceSheetRepository) GetByVendorID(vendorID int) ([]model.VendorPriceSheet, error) {
	var sheets []model.VendorPriceSheet
	err := r.db.Where("vendor_id = ?", vendorID).
		Preload("Items").
		Order("created_at DESC").
		Find(&sheets).Error
	return sheets, err
}

// GetRecent 获取最近的报价单
func (r *VendorPriceSheetRepository) GetRecent(limit int) ([]model.VendorPriceSheet, error) {
	var sheets []model.VendorPriceSheet
	err := r.db.Preload("Vendor").
		Order("created_at DESC").
		Limit(limit).
		Find(&sheets).Error
	return sheets, err
}

// Update 更新报价单
func (r *VendorPriceSheetRepository) Update(sheet *model.VendorPriceSheet) error {
	return r.db.Save(sheet).Error
}

// Delete 删除报价单（级联删除货源条目）
func (r *VendorPriceSheetRepository) Delete(id int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 先删除关联的货源条目
		if err := tx.Where("sheet_id = ?", id).Delete(&model.VendorItem{}).Error; err != nil {
			return err
		}
		// 再删除报价单
		return tx.Delete(&model.VendorPriceSheet{}, id).Error
	})
}
