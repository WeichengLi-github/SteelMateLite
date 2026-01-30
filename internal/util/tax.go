package util

// 税务计算工具
// 默认税率 13%

const DefaultTaxRate = 0.13

// ToNoTax 含税价转不含税价
func ToNoTax(taxedPrice float64) float64 {
	return taxedPrice / (1 + DefaultTaxRate)
}

// ToTaxed 不含税价转含税价
func ToTaxed(noTaxPrice float64) float64 {
	return noTaxPrice * (1 + DefaultTaxRate)
}

// CalculatePriceNoTax 根据是否含税计算不含税价格
func CalculatePriceNoTax(price float64, isTaxIncluded bool) float64 {
	if isTaxIncluded {
		return ToNoTax(price)
	}
	return price
}

// CalculatePriceTaxed 根据是否含税计算含税价格
func CalculatePriceTaxed(price float64, isTaxIncluded bool) float64 {
	if !isTaxIncluded {
		return ToTaxed(price)
	}
	return price
}
