package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/steelmate/lite/internal/service"
	"gorm.io/gorm"
)

// GenerateContractHandler 生成合同PDF
// POST /api/contracts/generate
func GenerateContractHandler(c *gin.Context) {
	var req struct {
		OrderID      int    `json:"order_id" binding:"required"`
		DeliveryDate string `json:"delivery_date"`
		Terms        string `json:"terms"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	contractService := service.NewContractService(db)

	pdfPath, err := contractService.GenerateContract(
		req.OrderID, req.DeliveryDate, req.Terms,
	)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	SuccessResponse(c, gin.H{
		"pdf_path":  pdfPath,
		"html_path": pdfPath,
		"message":   "合同生成成功",
	})
}

// DownloadContractHandler 下载合同PDF
// GET /api/contracts/download?path=xxx
func DownloadContractHandler(c *gin.Context) {
	pdfPath := c.Query("path")
	if pdfPath == "" {
		ErrorResponse(c, http.StatusBadRequest, "path is required")
		return
	}

	// 发送文件
	c.File(pdfPath)
}
