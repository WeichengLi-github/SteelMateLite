package repository

import (
	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// VendorItemRepository 供应商货源数据访问层
type VendorItemRepository struct {
	db *gorm.DB
}

// NewVendorItemRepository 创建供应商货源仓库实例
func NewVendorItemRepository(db *gorm.DB) *VendorItemRepository {
	return &VendorItemRepository{db: db}
}

// Create 创建单个货源条目
func (r *VendorItemRepository) Create(item *model.VendorItem) error {
	item.CalculatePriceNoTax()
	return r.db.Create(item).Error
}

// BatchCreate 批量创建货源条目
func (r *VendorItemRepository) BatchCreate(items []model.VendorItem) error {
	for i := range items {
		items[i].CalculatePriceNoTax()
	}
	return r.db.Create(&items).Error
}

// GetBySheetID 根据报价单ID获取货源列表
func (r *VendorItemRepository) GetBySheetID(sheetID int) ([]model.VendorItem, error) {
	var items []model.VendorItem
	err := r.db.Where("sheet_id = ?", sheetID).
		Preload("Product").
		Preload("Sheet"). // 确保前端能拿到 vendor_id
		Find(&items).Error
	return items, err
}

// GetByProductID 根据产品ID获取有效货源（用于选货）
func (r *VendorItemRepository) GetByProductID(productID int) ([]model.VendorItem, error) {
	var items []model.VendorItem
	err := r.db.Where("product_id = ? AND is_active = ?", productID, true).
		Preload("Sheet").
		Preload("Sheet.Vendor").
		Order("price_no_tax ASC"). // 按不含税价排序
		Find(&items).Error
	return items, err
}

// GetUnmatched 获取未匹配产品的货源条目
func (r *VendorItemRepository) GetUnmatched(sheetID int) ([]model.VendorItem, error) {
	var items []model.VendorItem
	err := r.db.Where("sheet_id = ? AND product_id IS NULL", sheetID).
		Find(&items).Error
	return items, err
}

// Update 更新货源条目（主要用于手动校对）
func (r *VendorItemRepository) Update(item *model.VendorItem) error {
	item.CalculatePriceNoTax()
	return r.db.Save(item).Error
}

// UpdateProductMatch 更新产品匹配（手动校对）
func (r *VendorItemRepository) UpdateProductMatch(id int, productID int, confidence float64) error {
	return r.db.Model(&model.VendorItem{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"product_id":       productID,
			"match_confidence": confidence,
		}).Error
}

// Deactivate 设为无效
func (r *VendorItemRepository) Deactivate(id int) error {
	return r.db.Model(&model.VendorItem{}).
		Where("id = ?", id).
		Update("is_active", false).Error
}
