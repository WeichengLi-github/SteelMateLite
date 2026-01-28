package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/steelmate/lite/internal/model"
	"github.com/steelmate/lite/internal/service"
	"github.com/steelmate/lite/internal/util"
	"gorm.io/gorm"
)

// Response 统一响应结构
// 参考文档：docs/API_spec.md - 基础信息
type Response struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: 200,
		Data: data,
	})
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, code int, message string) {
	c.JSON(code, Response{
		Code:    code,
		Message: message,
	})
}

// ========== 认证模块 (docs/API_spec.md § 1) ==========

// LoginHandler 登录接口
// POST /api/auth/login
func LoginHandler(c *gin.Context) {
	// TODO: 实现登录逻辑
	// 1. 验证用户名密码
	// 2. 创建Session
	// 3. 返回用户信息和权限
	ErrorResponse(c, http.StatusNotImplemented, "待实现")
}

// LogoutHandler 登出接口
// POST /api/auth/logout
func LogoutHandler(c *gin.Context) {
	// TODO: 实现登出逻辑
	ErrorResponse(c, http.StatusNotImplemented, "待实现")
}

// ========== 价格市场模块 (docs/API_spec.md § 2) ==========

// CreatePriceHandler 录入今日行情
// POST /api/market/prices
func CreatePriceHandler(c *gin.Context) {
	var req struct {
		ProductID  int     `json:"product_id" binding:"required"`
		VendorName string  `json:"vendor_name" binding:"required"`
		Price      float64 `json:"price" binding:"required,gt=0"`
		PriceType  string  `json:"price_type" binding:"required,oneof=taxed bare"`
		Remark     string  `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// 获取数据库实例
	db := c.MustGet("db").(*gorm.DB)

	priceHistory := model.PriceHistory{
		ProductID:  req.ProductID,
		VendorName: req.VendorName,
		Price:      req.Price,
		PriceType:  req.PriceType,
		Remark:     req.Remark,
	}

	if err := db.Create(&priceHistory).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "保存失败")
		return
	}

	SuccessResponse(c, priceHistory)
}

// GetPricesHandler 获取当日行情
// GET /api/market/prices?date=2026-01-23&product_id=5
func GetPricesHandler(c *gin.Context) {
	// TODO: 实现价格查询
	ErrorResponse(c, http.StatusNotImplemented, "待实现")
}

// GetPriceTrendHandler 价格趋势图数据
// GET /api/market/prices/trend?product_id=5&days=7
func GetPriceTrendHandler(c *gin.Context) {
	// TODO: 实现趋势数据查询
	ErrorResponse(c, http.StatusNotImplemented, "待实现")
}

// ========== 库存管理模块 (docs/API_spec.md § 3) ==========

// UploadInventoryHandler 拍照入库
// POST /api/inventory/upload
func UploadInventoryHandler(c *gin.Context) {
	// 解析表单数据
	form, err := c.MultipartForm()
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid form data")
		return
	}

	// 获取参数
	productIDStr := c.PostForm("product_id")
	quantityPcsStr := c.PostForm("quantity_pcs")
	quantityWeightStr := c.PostForm("quantity_weight")
	batchCostStr := c.PostForm("batch_cost")
	locationNote := c.PostForm("location_note")

	productID, _ := strconv.Atoi(productIDStr)
	quantityPcs, _ := strconv.Atoi(quantityPcsStr)
	quantityWeight, _ := strconv.ParseFloat(quantityWeightStr, 64)
	batchCost, _ := strconv.ParseFloat(batchCostStr, 64)

	if productID == 0 || quantityWeight == 0 || batchCost == 0 {
		ErrorResponse(c, http.StatusBadRequest, "missing required parameters")
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	// 创建库存批次
	batch := model.InventoryBatch{
		ProductID:      productID,
		BatchCost:      batchCost,
		QuantityPcs:    quantityPcs,
		QuantityWeight: quantityWeight,
	}

	if err := db.Create(&batch).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "创建库存失败")
		return
	}

	// 处理图片
	files := form.File["images[]"]
	uploadedImages := []string{}

	for _, file := range files {
		// 打开上传的文件
		src, err := file.Open()
		if err != nil {
			continue
		}
		defer src.Close()

		// 生成存储路径
		destPath := util.GenerateImagePath("./uploads")

		// 压缩并保存
		if err := util.CompressImage(src, destPath); err != nil {
			continue
		}

		// 保存图片记录
		image := model.InventoryImage{
			BatchID:      batch.ID,
			ImagePath:    destPath,
			LocationNote: locationNote,
			IsLatest:     true,
			ActionType:   "入库",
		}
		db.Create(&image)
		uploadedImages = append(uploadedImages, destPath)
	}

	SuccessResponse(c, gin.H{
		"batch_id":        batch.ID,
		"uploaded_images": uploadedImages,
		"quantity_weight": quantityWeight,
	})
}

// GetInventoryListHandler 查询库存列表
// GET /api/inventory/list?product_id=5 (可选)
func GetInventoryListHandler(c *gin.Context) {
	productIDStr := c.Query("product_id")
	db := c.MustGet("db").(*gorm.DB)
	inventoryService := service.NewInventoryService(db)

	// 如果没有product_id，返回所有库存
	if productIDStr == "" {
		batches, err := inventoryService.GetAllInventory()
		if err != nil {
			ErrorResponse(c, http.StatusInternalServerError, "查询失败")
			return
		}

		// 计算总锁定库存
		var totalLocked float64
		for _, batch := range batches {
			totalLocked += batch.LockedWeight
		}

		SuccessResponse(c, gin.H{
			"batches":      batches,
			"total_locked": totalLocked,
		})
		return
	}

	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid product_id")
		return
	}

	batches, err := inventoryService.GetInventoryByProduct(productID)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "查询失败")
		return
	}

	// 计算加权平均成本
	avgCost, _ := inventoryService.CalculateWeightedAverageCost(productID)

	// 计算总库存和可售库存
	var totalWeight, lockedWeight float64
	for _, batch := range batches {
		totalWeight += batch.QuantityWeight
		lockedWeight += batch.LockedWeight
	}

	SuccessResponse(c, gin.H{
		"product_id":       productID,
		"total_weight":     totalWeight,
		"locked_weight":    lockedWeight,
		"available_weight": totalWeight - lockedWeight,
		"avg_cost":         avgCost,
		"batches":          batches,
	})
}

// GetInventoryHistoryHandler 获取库存历史照片
// GET /api/inventory/images/history?batch_id=23
func GetInventoryHistoryHandler(c *gin.Context) {
	// TODO: 实现历史照片查询
	ErrorResponse(c, http.StatusNotImplemented, "待实现")
}

// UpdateInventoryImageHandler 更新库存照片
// POST /api/inventory/images/update
func UpdateInventoryImageHandler(c *gin.Context) {
	// TODO: 实现照片更新
	// 1. 将旧图 is_latest 设为 false
	// 2. 上传新图并设为 latest
	ErrorResponse(c, http.StatusNotImplemented, "待实现")
}

// GetInventoryAlertsHandler 库存预警
// GET /api/inventory/alerts
func GetInventoryAlertsHandler(c *gin.Context) {
	// TODO: 实现预警查询
	ErrorResponse(c, http.StatusNotImplemented, "待实现")
}

// ========== 报价系统 (docs/API_spec.md § 4) ==========

// GenerateQuoteHandler 生成报价
// POST /api/quote/generate
func GenerateQuoteHandler(c *gin.Context) {
	var params service.QuoteParams

	if err := c.ShouldBindJSON(&params); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	inventoryService := service.NewInventoryService(db)
	quoteService := service.NewQuoteService(inventoryService)

	result, err := quoteService.GenerateQuote(params)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// 权限控制：检查用户角色
	userRole := c.GetString("user_role")
	if userRole == "sales" {
		// 销售不可见成本和利润
		SuccessResponse(c, gin.H{
			"suggested_price": result.SuggestedPrice,
		})
	} else {
		// 老板可见全部信息
		SuccessResponse(c, result)
	}
}

// ConfirmQuoteHandler 确认成交（锁货）
// POST /api/quote/confirm
// 支持多产品订单创建
func ConfirmQuoteHandler(c *gin.Context) {
	// 订单项结构
	type OrderItemReq struct {
		ProductID      int     `json:"product_id"`
		QuantityWeight float64 `json:"quantity_weight"`
		UnitPrice      float64 `json:"unit_price"`
		Subtotal       float64 `json:"subtotal"`
		SourceType     string  `json:"source_type"`
	}

	var req struct {
		// 兼容旧格式（单产品）
		QuoteID    int     `json:"quote_id"`
		CustomerID int     `json:"customer_id" binding:"required"`
		ProductID  int     `json:"product_id"`
		Quantity   float64 `json:"quantity"`
		Price      float64 `json:"price"`
		SourceType string  `json:"source_type"`
		// 新格式（多产品）
		Items       []OrderItemReq `json:"items"`
		ShippingFee float64        `json:"shipping_fee"`
		TotalAmount float64        `json:"total_amount"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	inventoryService := service.NewInventoryService(db)
	orderService := service.NewOrderService(db, inventoryService)

	// 构建订单项
	var orderItems []model.OrderItem
	var totalAmount float64
	var sourceType string = "own"

	if len(req.Items) > 0 {
		// 新格式：多产品
		for _, item := range req.Items {
			subtotal := item.Subtotal
			if subtotal == 0 {
				subtotal = item.UnitPrice * item.QuantityWeight
			}
			orderItems = append(orderItems, model.OrderItem{
				ProductID:      item.ProductID,
				QuantityWeight: item.QuantityWeight,
				UnitPrice:      item.UnitPrice,
				Subtotal:       subtotal,
			})
			totalAmount += subtotal
			if item.SourceType == "peer" {
				sourceType = "peer"
			}
		}
		totalAmount += req.ShippingFee
		if req.TotalAmount > 0 {
			totalAmount = req.TotalAmount
		}
	} else if req.ProductID > 0 && req.Quantity > 0 {
		// 兼容旧格式：单产品
		orderItems = append(orderItems, model.OrderItem{
			ProductID:      req.ProductID,
			QuantityWeight: req.Quantity,
			UnitPrice:      req.Price,
			Subtotal:       req.Price * req.Quantity,
		})
		totalAmount = req.Price * req.Quantity
		sourceType = req.SourceType
	} else {
		ErrorResponse(c, http.StatusBadRequest, "请提供有效的产品信息")
		return
	}

	// 创建订单
	order := &model.Order{
		CustomerID:  req.CustomerID,
		SourceType:  sourceType,
		TotalAmount: totalAmount,
		Items:       orderItems,
	}

	if err := orderService.CreateOrder(order); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	SuccessResponse(c, gin.H{
		"order_id": order.ID,
		"order_no": order.OrderNo,
		"status":   order.Status,
	})
}

// ========== 订单系统 (docs/API_spec.md § 5) ==========

// GetOrdersHandler 订单列表
// GET /api/orders?status=shipping&customer_id=12&page=1&size=20
func GetOrdersHandler(c *gin.Context) {
	status := c.Query("status")
	customerIDStr := c.Query("customer_id")
	pageStr := c.DefaultQuery("page", "1")
	sizeStr := c.DefaultQuery("size", "20")

	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	db := c.MustGet("db").(*gorm.DB)
	query := db.Model(&model.Order{}).Preload("Customer").Preload("Items.Product")

	// 过滤条件
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if customerIDStr != "" {
		customerID, _ := strconv.Atoi(customerIDStr)
		query = query.Where("customer_id = ?", customerID)
	}

	// 统计总数
	var total int64
	query.Count(&total)

	// 分页查询
	var orders []model.Order
	offset := (page - 1) * size
	err := query.Order("created_at DESC").Offset(offset).Limit(size).Find(&orders).Error
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "查询失败")
		return
	}

	SuccessResponse(c, gin.H{
		"total": total,
		"page":  page,
		"size":  size,
		"data":  orders,
	})
}

// GetOrderDetailHandler 订单详情
// GET /api/orders/:id
func GetOrderDetailHandler(c *gin.Context) {
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid order id")
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	var order model.Order

	err = db.Preload("Customer").Preload("Items.Product").Preload("Payments").
		First(&order, orderID).Error
	if err != nil {
		ErrorResponse(c, http.StatusNotFound, "订单不存在")
		return
	}

	SuccessResponse(c, order)
}

// UpdateOrderPriceHandler 修改订单价格
// PATCH /api/orders/:id/price
func UpdateOrderPriceHandler(c *gin.Context) {
	// TODO: 实现价格修改
	ErrorResponse(c, http.StatusNotImplemented, "待实现")
}

// CancelOrderHandler 取消订单
// POST /api/orders/:id/cancel
func CancelOrderHandler(c *gin.Context) {
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid order id")
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	inventoryService := service.NewInventoryService(db)
	orderService := service.NewOrderService(db, inventoryService)

	if err := orderService.CancelOrder(orderID); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	SuccessResponse(c, gin.H{
		"message": "订单已取消",
	})
}

// UpdateOrderStatusHandler 更新订单状态
// PATCH /api/orders/:id/status
func UpdateOrderStatusHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "无效的订单ID")
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// 有效状态列表
	validStatuses := map[string]bool{
		"pending":   true,
		"locked":    true,
		"shipping":  true,
		"shipped":   true,
		"completed": true,
		"cancelled": true,
	}
	if !validStatuses[req.Status] {
		ErrorResponse(c, http.StatusBadRequest, "无效的状态值")
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	// 查找订单
	var order model.Order
	if err := db.First(&order, id).Error; err != nil {
		ErrorResponse(c, http.StatusNotFound, "订单不存在")
		return
	}

	// 更新状态
	order.Status = req.Status
	if err := db.Save(&order).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "更新失败")
		return
	}

	SuccessResponse(c, gin.H{
		"order_id": order.ID,
		"status":   order.Status,
	})
}

// CreatePaymentHandler 记录付款
// POST /api/orders/:id/payments
func CreatePaymentHandler(c *gin.Context) {
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "invalid order id")
		return
	}

	var req model.Payment
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	// 开启事务
	err = db.Transaction(func(tx *gorm.DB) error {
		// 查询订单
		var order model.Order
		if err := tx.First(&order, orderID).Error; err != nil {
			return err
		}

		// 创建付款记录
		req.OrderID = orderID
		if err := tx.Create(&req).Error; err != nil {
			return err
		}

		// 更新订单已付金额
		order.PaidAmount += req.Amount

		// 检查是否全额支付
		if order.PaidAmount >= order.TotalAmount {
			order.Status = "completed"
		}

		return tx.Save(&order).Error
	})

	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "付款记录失败")
		return
	}

	SuccessResponse(c, req)
}
