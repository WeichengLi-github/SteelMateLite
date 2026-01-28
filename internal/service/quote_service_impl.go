package service

import (
	"errors"
	"math"
)

// QuoteServiceImpl 报价服务实现
type QuoteServiceImpl struct {
	inventoryService InventoryService
}

// NewQuoteService 创建报价服务实例
func NewQuoteService(inventoryService InventoryService) QuoteService {
	return &QuoteServiceImpl{
		inventoryService: inventoryService,
	}
}

// GenerateQuote 生成报价
// 参考文档：docs/PRD.md § 3.2 BR-QUO-001/002
func (s *QuoteServiceImpl) GenerateQuote(params QuoteParams) (*QuoteResult, error) {
	var costPrice float64
	var err error

	// 根据货源类型确定成本价
	if params.SourceType == "own" {
		// 自有库存：使用加权平均成本
		costPrice, err = s.inventoryService.CalculateWeightedAverageCost(params.ProductID)
		if err != nil {
			return nil, err
		}
	} else if params.SourceType == "peer" {
		// 同行调货：使用调货进价
		if params.PeerCost <= 0 {
			return nil, errors.New("peer cost must be provided for peer sourcing")
		}
		costPrice = params.PeerCost
	} else {
		return nil, errors.New("invalid source type")
	}

	// 计算成本明细
	subtotalCost := costPrice * params.Quantity
	totalCost := subtotalCost + params.ShippingFee

	// 计算建议售价
	// 公式：报价 = (进价 + 运费) / (1 - 税点) + 期望利润
	// 这里简化为：报价 = 总成本 / (1 - 税点) * 合理加价系数
	taxRate := 0.13 // 默认税率
	if !params.TaxIncluded {
		taxRate = 0
	}

	// 建议售价 = 总成本 / (1 - 税率) * 1.08 (8%毛利)
	suggestedPrice := (totalCost / (1 - taxRate)) * 1.08
	
	// 计算利润
	profit := suggestedPrice - totalCost
	profitRate := 0.0
	if suggestedPrice > 0 {
		profitRate = profit / suggestedPrice
	}

	// 四舍五入到小数点后2位
	suggestedPrice = math.Round(suggestedPrice*100) / 100
	profit = math.Round(profit*100) / 100
	profitRate = math.Round(profitRate*10000) / 10000

	return &QuoteResult{
		SuggestedPrice: suggestedPrice,
		CostBreakdown: CostBreakdown{
			AvgCost:      costPrice,
			SubtotalCost: subtotalCost,
			ShippingFee:  params.ShippingFee,
			TotalCost:    totalCost,
		},
		Profit:     profit,
		ProfitRate: profitRate,
	}, nil
}
