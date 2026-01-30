package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/steelmate/lite/internal/model"
	"github.com/steelmate/lite/internal/repository"
	"gorm.io/gorm"
)

// GetProductsHandler 获取产品列表
// GET /api/products?keyword=螺纹钢
func GetProductsHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)

	keyword := c.Query("keyword")

	var products []model.Product
	var err error

	if keyword != "" {
		products, err = repo.Search(keyword)
	} else {
		products, err = repo.GetAll()
	}

	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "查询失败")
		return
	}

	SuccessResponse(c, products)
}

// GetProductDetailHandler 获取产品详情
// GET /api/products/:id
func GetProductDetailHandler(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid product id")
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)

	product, err := repo.GetByID(productID)
	if err != nil {
		ErrorResponse(c, http.StatusNotFound, "产品不存在")
		return
	}

	SuccessResponse(c, product)
}

// GetCustomersHandler 获取客户列表
// GET /api/customers?keyword=王
func GetCustomersHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	keyword := c.Query("keyword")

	query := db.Model(&model.Customer{})
	if keyword != "" {
		pattern := "%" + keyword + "%"
		query = query.Where("company_name LIKE ? OR contact_name LIKE ? OR phone LIKE ?",
			pattern, pattern, pattern)
	}

	var customers []model.Customer
	if err := query.Order("created_at DESC").Find(&customers).Error; err != nil {
		// DEBUG: 返回详细错误
		ErrorResponse(c, http.StatusInternalServerError, "查询失败: "+err.Error())
		return
	}

	SuccessResponse(c, customers)
}

// CreateCustomerHandler 创建客户
// POST /api/customers
func CreateCustomerHandler(c *gin.Context) {
	var customer model.Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	if err := db.Create(&customer).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "创建失败")
		return
	}

	SuccessResponse(c, customer)
}

// GetCustomerDetailHandler 获取客户详情
// GET /api/customers/:id
func GetCustomerDetailHandler(c *gin.Context) {
	customerID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid customer id")
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	var customer model.Customer

	if err := db.First(&customer, customerID).Error; err != nil {
		ErrorResponse(c, http.StatusNotFound, "客户不存在")
		return
	}

	SuccessResponse(c, customer)
}

// CreateProductHandler 创建产品
// POST /api/products
func CreateProductHandler(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	if err := db.Create(&product).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "创建失败: "+err.Error())
		return
	}

	SuccessResponse(c, product)
}

// UpdateProductHandler 更新产品
// PATCH /api/products/:id
func UpdateProductHandler(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid product id")
		return
	}

	var input struct {
		Name string `json:"name"`
		Spec string `json:"spec"`
		Unit string `json:"unit"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	var product model.Product
	if err := db.First(&product, productID).Error; err != nil {
		ErrorResponse(c, http.StatusNotFound, "产品不存在")
		return
	}

	// 更新字段
	if input.Name != "" {
		product.Name = input.Name
	}
	if input.Spec != "" {
		product.Spec = input.Spec
	}
	if input.Unit != "" {
		product.Unit = input.Unit
	}

	if err := db.Save(&product).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "更新失败")
		return
	}

	SuccessResponse(c, product)
}

// DeleteProductHandler 删除产品
// DELETE /api/products/:id
func DeleteProductHandler(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid product id")
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	// 检查是否有关联的价格记录等
	var count int64
	db.Model(&model.DailyMarketPrice{}).Where("product_id = ?", productID).Count(&count)
	if count > 0 {
		ErrorResponse(c, http.StatusBadRequest, "该产品已有价格记录，无法删除")
		return
	}

	if err := db.Delete(&model.Product{}, productID).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "删除失败")
		return
	}

	SuccessResponse(c, gin.H{"message": "删除成功"})
}

// ClearProductsHandler 清空所有产品
// DELETE /api/products
func ClearProductsHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	force := c.Query("force") == "true"

	if !force {
		// 检查关联表
		var count int64
		// 检查 DailyMarketPrice
		db.Model(&model.DailyMarketPrice{}).Count(&count)
		if count > 0 {
			ErrorResponse(c, http.StatusBadRequest, "存在市场价格记录，请使用 force=true 强制删除")
			return
		}
		// 检查 OrderItem
		db.Model(&model.OrderItem{}).Count(&count)
		if count > 0 {
			ErrorResponse(c, http.StatusBadRequest, "存在订单记录，请使用 force=true 强制删除")
			return
		}
		// 检查 InventoryBatch
		db.Model(&model.InventoryBatch{}).Count(&count)
		if count > 0 {
			ErrorResponse(c, http.StatusBadRequest, "存在库存记录，请使用 force=true 强制删除")
			return
		}
	}

	if err := db.Exec("DELETE FROM products").Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "清空失败: "+err.Error())
		return
	}

	// 重置自增 ID (仅限 SQLite)
	db.Exec("DELETE FROM sqlite_sequence WHERE name='products'")

	SuccessResponse(c, gin.H{"message": "产品库已清空，重启服务可重新加载种子数据"})
}
