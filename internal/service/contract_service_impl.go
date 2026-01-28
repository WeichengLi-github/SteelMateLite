package service

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/steelmate/lite/internal/model"
	"github.com/steelmate/lite/internal/util"
	"gorm.io/gorm"
)

// ContractServiceImpl 合同服务实现
type ContractServiceImpl struct {
	db *gorm.DB
}

// NewContractService 创建合同服务实例
func NewContractService(db *gorm.DB) ContractService {
	return &ContractServiceImpl{db: db}
}

// ContractData 合同模板数据
type ContractData struct {
	ContractNo         string
	SignLocation       string
	SignDate           string
	SellerName         string
	SellerPhone        string
	SellerLegalPerson  string
	SellerBankName     string
	SellerBankAccount  string
	BuyerName          string
	BuyerLegalPerson   string
	BuyerContact       string
	BuyerPhone         string
	BuyerTaxID         string
	BuyerBankName      string
	BuyerBankAccount   string
	BuyerAddress       string
	Items              []ContractItem
	TotalAmount        float64
	TotalAmountChinese string
	DeliveryDate       string
	CustomTerms        string
}

// ContractItem 合同明细项
type ContractItem struct {
	ProductName string
	Spec        string
	Quantity    float64
	UnitPrice   float64
	Subtotal    float64
	Remark      string
}

// GenerateContract 生成合同PDF（通过HTML中间格式）
func (s *ContractServiceImpl) GenerateContract(orderID int, deliveryDate string, terms string) (string, error) {
	// 查询订单详情
	var order model.Order
	err := s.db.Preload("Customer").Preload("Items.Product").First(&order, orderID).Error
	if err != nil {
		return "", fmt.Errorf("订单不存在: %w", err)
	}

	// 准备合同数据
	contractData := ContractData{
		ContractNo:         order.OrderNo,
		SignLocation:       "大同", // 可配置
		SignDate:           time.Now().Format("2006.1.2"),
		SellerName:         "大同市同辉贸易有限公司", // 可配置
		SellerPhone:        "13700000000", // 可配置
		SellerLegalPerson:  "",            // 可配置
		SellerBankName:     "",            // 可配置
		SellerBankAccount:  "",            // 可配置
		BuyerName:          order.Customer.CompanyName,
		BuyerLegalPerson:   order.Customer.LegalPerson,
		BuyerContact:       order.Customer.ContactName,
		BuyerPhone:         order.Customer.Phone,
		BuyerTaxID:         order.Customer.TaxID,
		BuyerBankName:      order.Customer.BankName,
		BuyerBankAccount:   order.Customer.BankAccount,
		BuyerAddress:       order.Customer.Address,
		TotalAmount:        order.TotalAmount,
		TotalAmountChinese: util.NumberToChinese(order.TotalAmount),
		DeliveryDate:       deliveryDate,
		CustomTerms:        terms,
	}

	// 转换订单项
	for _, item := range order.Items {
		contractItem := ContractItem{
			ProductName: item.Product.Name,
			Spec:        item.Product.Spec,
			Quantity:    item.QuantityWeight,
			UnitPrice:   item.UnitPrice,
			Subtotal:    item.Subtotal,
			Remark:      "", // 可以从订单备注获取
		}
		contractData.Items = append(contractData.Items, contractItem)
	}

	// 读取模板
	tmplPath := filepath.Join(".", "internal", "templates", "contract.html")
	tmpl, err := template.New("contract.html").Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	}).ParseFiles(tmplPath)
	if err != nil {
		return "", fmt.Errorf("读取模板失败: %w", err)
	}

	// 渲染模板到HTML
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, contractData)
	if err != nil {
		return "", fmt.Errorf("渲染模板失败: %w", err)
	}

	// 生成文件名
	timestamp := time.Now().Unix()
	htmlFilename := fmt.Sprintf("contract_%s_%d.html", order.OrderNo, timestamp)
	pdfFilename := fmt.Sprintf("contract_%s_%d.pdf", order.OrderNo, timestamp)

	htmlPath := filepath.Join("./uploads/contracts", htmlFilename)
	pdfPath := filepath.Join("./uploads/contracts", pdfFilename)

	// 保存HTML文件
	err = os.WriteFile(htmlPath, buf.Bytes(), 0644)
	if err != nil {
		return "", fmt.Errorf("保存HTML失败: %w", err)
	}

	// 尝试转换为PDF（使用wkhtmltopdf，如果可用）
	// 如果wkhtmltopdf不可用，返回HTML路径并提示用户手动打印
	err = s.convertHTMLToPDF(htmlPath, pdfPath)
	if err != nil {
		// 转换失败，返回HTML路径，用户可以通过浏览器打印
		return "/uploads/contracts/" + htmlFilename, nil
	}

	return "/uploads/contracts/" + pdfFilename, nil
}

// convertHTMLToPDF 尝试将HTML转换为PDF
func (s *ContractServiceImpl) convertHTMLToPDF(htmlPath, pdfPath string) error {
	// 检查wkhtmltopdf是否可用
	_, err := exec.LookPath("wkhtmltopdf")
	if err != nil {
		// wkhtmltopdf不可用
		return fmt.Errorf("wkhtmltopdf未安装")
	}

	// 转换为绝对路径
	absHTMLPath, _ := filepath.Abs(htmlPath)
	absPDFPath, _ := filepath.Abs(pdfPath)

	// 执行转换
	cmd := exec.Command("wkhtmltopdf",
		"--encoding", "UTF-8",
		"--page-size", "A4",
		"--margin-top", "10mm",
		"--margin-bottom", "10mm",
		"--margin-left", "10mm",
		"--margin-right", "10mm",
		absHTMLPath,
		absPDFPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("PDF转换失败: %w, 输出: %s", err, string(output))
	}

	return nil
}
