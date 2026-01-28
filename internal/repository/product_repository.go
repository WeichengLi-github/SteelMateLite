package repository

import (
	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// ProductRepository 产品数据访问层
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository 创建产品仓库实例
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// GetAll 获取所有产品
func (r *ProductRepository) GetAll() ([]model.Product, error) {
	var products []model.Product
	err := r.db.Order("name, spec").Find(&products).Error
	return products, err
}

// GetByID 根据ID获取产品
func (r *ProductRepository) GetByID(id int) (*model.Product, error) {
	var product model.Product
	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// Search 搜索产品
func (r *ProductRepository) Search(keyword string) ([]model.Product, error) {
	var products []model.Product
	query := "%" + keyword + "%"
	err := r.db.Where("name LIKE ? OR spec LIKE ?", query, query).
		Order("name, spec").
		Find(&products).Error
	return products, err
}
