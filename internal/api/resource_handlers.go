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
