package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/steelmate/lite/internal/model"
	"github.com/steelmate/lite/internal/service"
	"gorm.io/gorm"
)

// GenerateOutboundOrderHandler 生成出库单
// POST /api/logistics/outbound-order
func GenerateOutboundOrderHandler(c *gin.Context) {
	var req struct {
		OrderID      int    `json:"order_id" binding:"required"`
		DeliveryDate string `json:"delivery_date"`
		Remark       string `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	logisticsService := service.NewLogisticsService(db)

	path, err := logisticsService.GenerateOutboundOrder(req.OrderID, req.DeliveryDate, req.Remark)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	SuccessResponse(c, gin.H{
		"html_path": path,
		"message":   "出库单生成成功",
	})
}

// GenerateDispatchNoteHandler 生成派车单
// POST /api/logistics/dispatch-note
func GenerateDispatchNoteHandler(c *gin.Context) {
	var req struct {
		OrderID      int    `json:"order_id" binding:"required"`
		DeliveryDate string `json:"delivery_date"`
		Remark       string `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	logisticsService := service.NewLogisticsService(db)

	path, err := logisticsService.GenerateDispatchNote(req.OrderID, req.DeliveryDate, req.Remark)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	SuccessResponse(c, gin.H{
		"html_path": path,
		"message":   "派车单生成成功",
	})
}

// GetUnpaidOrdersHandler 查询未收款订单
// GET /api/finance/unpaid-orders
func GetUnpaidOrdersHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var orders []model.Order
	err := db.Preload("Customer").Preload("Items.Product").
		Where("total_amount > paid_amount").
		Order("created_at DESC").
		Find(&orders).Error

	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "查询失败")
		return
	}

	// 计算每个订单的欠款
	var result []gin.H
	for _, order := range orders {
		result = append(result, gin.H{
			"order":         order,
			"unpaid_amount": order.TotalAmount - order.PaidAmount,
		})
	}

	SuccessResponse(c, result)
}

// GetPaymentHistoryHandler 查询收款历史
// GET /api/finance/payment-history?order_id=1
func GetPaymentHistoryHandler(c *gin.Context) {
	orderIDStr := c.Query("order_id")

	// 如果order_id为空，返回空数组
	if orderIDStr == "" {
		SuccessResponse(c, []model.Payment{})
		return
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		SuccessResponse(c, []model.Payment{})
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	var payments []model.Payment
	err = db.Where("order_id = ?", orderID).Order("payment_date DESC").Find(&payments).Error
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "查询失败")
		return
	}

	SuccessResponse(c, payments)
}
