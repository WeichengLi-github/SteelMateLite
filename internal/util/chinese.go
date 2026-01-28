package util

import (
	"strings"
)

// NumberToChinese 将数字转换为中文大写金额
// 例如: 12345.67 -> 壹万贰仟叁佰肆拾伍元陆角柒分
func NumberToChinese(amount float64) string {
	if amount == 0 {
		return "零元整"
	}

	// 中文数字
	chineseNumbers := []string{"零", "壹", "贰", "叁", "肆", "伍", "陆", "柒", "捌", "玖"}
	// 单位
	units := []string{"", "拾", "佰", "仟"}
	bigUnits := []string{"", "万", "亿"}

	// 分离整数和小数部分
	yuan := int(amount)
	jiao := int((amount - float64(yuan)) * 10)
	fen := int((amount-float64(yuan))*100) % 10

	result := ""

	// 处理元（整数部分）
	if yuan == 0 {
		result = "零"
	} else {
		strYuan := ""
		unitIndex := 0
		zeroCount := 0

		for yuan > 0 {
			digit := yuan % 10
			yuan = yuan / 10

			if digit == 0 {
				zeroCount++
			} else {
				if zeroCount > 0 {
					strYuan = "零" + strYuan
				}
				strYuan = chineseNumbers[digit] + units[unitIndex%4] + strYuan
				zeroCount = 0
			}

			// 处理万、亿
			if unitIndex%4 == 3 && unitIndex > 0 {
				strYuan = bigUnits[unitIndex/4] + strYuan
			}

			unitIndex++
		}

		result = strings.TrimPrefix(strYuan, "零")
	}

	result += "元"

	// 处理角分
	if jiao == 0 && fen == 0 {
		result += "整"
	} else {
		if jiao != 0 {
			result += chineseNumbers[jiao] + "角"
		} else if fen != 0 {
			result += "零"
		}
		if fen != 0 {
			result += chineseNumbers[fen] + "分"
		}
	}

	return result
}
