package api

import (
	"fmt"
	"net/http"
	
	"github.com/gin-gonic/gin"
	"github.com/steelmate/lite/internal/service"
	"gorm.io/gorm"
)

// GenerateReconciliationLinkHandler 生成对账链接
// POST /api/reconciliation/generate
func GenerateReconciliationLinkHandler(c *gin.Context) {
	var req struct {
		PeerID    int    `json:"peer_id" binding:"required"`
		StartDate string `json:"start_date" binding:"required"`
		EndDate   string `json:"end_date" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	reconciliationService := service.NewReconciliationService(db)

	link, err := reconciliationService.GenerateReconciliationLink(
		req.PeerID, req.StartDate, req.EndDate,
	)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// 返回链接信息
	SuccessResponse(c, gin.H{
		"token":        link.Token,
		"link":         fmt.Sprintf("/reconciliation/view?token=%s", link.Token),
		"total_amount": link.TotalAmount,
		"expires_at":   link.ExpiresAt,
	})
}

// ViewReconciliationHandler 查看对账明细
// GET /api/reconciliation/view?token=xxx
func ViewReconciliationHandler(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		ErrorResponse(c, http.StatusBadRequest, "token is required")
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	reconciliationService := service.NewReconciliationService(db)

	orders, err := reconciliationService.GetReconciliationDetails(token)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	SuccessResponse(c, orders)
}
