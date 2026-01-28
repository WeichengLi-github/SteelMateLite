package service

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// LogisticsServiceImpl 物流服务实现
type LogisticsServiceImpl struct {
	db *gorm.DB
}

// NewLogisticsService 创建物流服务实例
func NewLogisticsService(db *gorm.DB) LogisticsService {
	return &LogisticsServiceImpl{db: db}
}

// LogisticsDocument 物流单据数据
type LogisticsDocument struct {
	OrderNo       string
	DeliveryDate  string
	CustomerName  string
	ContactName   string
	Phone         string
	Address       string
	Items         []LogisticsItem
	TotalAmount   float64
	TotalQuantity float64
	Remark        string
}

// LogisticsItem 物流明细项
type LogisticsItem struct {
	ProductName string
	Spec        string
	Quantity    float64
	UnitPrice   float64
	Subtotal    float64
}

// GenerateOutboundOrder 生成出库单
func (s *LogisticsServiceImpl) GenerateOutboundOrder(orderID int, deliveryDate string, remark string) (string, error) {
	// 查询订单详情
	var order model.Order
	err := s.db.Preload("Customer").Preload("Items.Product").First(&order, orderID).Error
	if err != nil {
		return "", fmt.Errorf("订单不存在: %w", err)
	}

	// 计算总数量
	var totalQuantity float64
	var items []LogisticsItem
	for _, item := range order.Items {
		totalQuantity += item.QuantityWeight
		items = append(items, LogisticsItem{
			ProductName: item.Product.Name,
			Spec:        item.Product.Spec,
			Quantity:    item.QuantityWeight,
			UnitPrice:   item.UnitPrice,
			Subtotal:    item.Subtotal,
		})
	}

	// 准备数据
	docData := LogisticsDocument{
		OrderNo:       order.OrderNo,
		DeliveryDate:  deliveryDate,
		CustomerName:  order.Customer.CompanyName,
		ContactName:   order.Customer.ContactName,
		Phone:         order.Customer.Phone,
		Address:       order.Customer.Address,
		Items:         items,
		TotalAmount:   order.TotalAmount,
		TotalQuantity: totalQuantity,
		Remark:        remark,
	}

	return s.renderTemplate("outbound_order.html", docData, fmt.Sprintf("outbound_%s_%d.html", order.OrderNo, time.Now().Unix()))
}

// GenerateDispatchNote 生成派车单（隐藏价格）
func (s *LogisticsServiceImpl) GenerateDispatchNote(orderID int, deliveryDate string, remark string) (string, error) {
	// 查询订单详情
	var order model.Order
	err := s.db.Preload("Customer").Preload("Items.Product").First(&order, orderID).Error
	if err != nil {
		return "", fmt.Errorf("订单不存在: %w", err)
	}

	// 计算总数量
	var totalQuantity float64
	var items []LogisticsItem
	for _, item := range order.Items {
		totalQuantity += item.QuantityWeight
		items = append(items, LogisticsItem{
			ProductName: item.Product.Name,
			Spec:        item.Product.Spec,
			Quantity:    item.QuantityWeight,
			// 注意：派车单不包含价格信息
		})
	}

	// 准备数据
	docData := LogisticsDocument{
		OrderNo:       order.OrderNo,
		DeliveryDate:  deliveryDate,
		CustomerName:  order.Customer.CompanyName,
		ContactName:   order.Customer.ContactName,
		Phone:         order.Customer.Phone,
		Address:       order.Customer.Address,
		Items:         items,
		TotalQuantity: totalQuantity,
		Remark:        remark,
	}

	return s.renderTemplate("dispatch_note.html", docData, fmt.Sprintf("dispatch_%s_%d.html", order.OrderNo, time.Now().Unix()))
}

// renderTemplate 渲染HTML模板
func (s *LogisticsServiceImpl) renderTemplate(templateName string, data interface{}, filename string) (string, error) {
	// 读取模板
	tmplPath := filepath.Join(".", "internal", "templates", templateName)
	tmpl, err := template.New(templateName).Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	}).ParseFiles(tmplPath)
	if err != nil {
		return "", fmt.Errorf("读取模板失败: %w", err)
	}

	// 渲染模板
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "", fmt.Errorf("渲染模板失败: %w", err)
	}

	// 保存HTML文件
	outputPath := filepath.Join("./uploads/logistics", filename)

	// 确保目录存在
	os.MkdirAll(filepath.Dir(outputPath), 0755)

	err = os.WriteFile(outputPath, buf.Bytes(), 0644)
	if err != nil {
		return "", fmt.Errorf("保存HTML失败: %w", err)
	}

	// 返回相对路径供前端访问
	return "/uploads/logistics/" + filename, nil
}
