package util

import (
	"strings"
)

// ========================================
// 品类检测与匹配工具
// ========================================

// DetectCategory 根据品名检测品类代码
// 衬塑管、涂塑管等归入镀锌管大类
func DetectCategory(productName string) string {
	name := strings.ToLower(productName)

	// 镀锌管及其变种（衬塑、涂塑等）
	if strings.Contains(name, "镀锌") ||
		strings.Contains(name, "衬塑") ||
		strings.Contains(name, "涂塑") {
		return "galvanized_pipe"
	}

	// 焊管
	if strings.Contains(name, "焊管") {
		return "welded_pipe"
	}

	// 无缝管
	if strings.Contains(name, "无缝管") || strings.Contains(name, "无缝钢管") {
		return "seamless_pipe"
	}

	// 角钢
	if strings.Contains(name, "角钢") {
		return "angle_steel"
	}

	// 槽钢
	if strings.Contains(name, "槽钢") {
		return "channel_steel"
	}

	// 工字钢
	if strings.Contains(name, "工字钢") {
		return "i_steel"
	}

	// 螺纹钢
	if strings.Contains(name, "螺纹钢") {
		return "rebar"
	}

	return ""
}

// NormalizeSizeFromSpec 从原始规格字符串中提取口径并归一化
// 例如: "273x4.0" -> 提取 273 -> 归一化为 "DN250" 或保留原值
func NormalizeSizeFromSpec(rawSpec string) string {
	if rawSpec == "" {
		return ""
	}

	// 尝试直接归一化（可能包含 DN 或 寸）
	normalized := NormalizeSpec(rawSpec)
	if strings.HasPrefix(normalized, "DN") {
		return normalized
	}

	// 尝试从 "NNNxM.M" 格式提取外径
	// 常见外径到DN的映射
	outerDiameterMap := map[string]string{
		"21":  "DN15",
		"27":  "DN20",
		"34":  "DN25",
		"42":  "DN32",
		"48":  "DN40",
		"60":  "DN50",
		"76":  "DN65",
		"89":  "DN80",
		"114": "DN100",
		"140": "DN125",
		"165": "DN150",
		"219": "DN200",
		"273": "DN250",
		"325": "DN300",
		"377": "DN350",
		"426": "DN400",
		"478": "DN450",
		"529": "DN500",
		"630": "DN600",
	}

	// 提取第一个数字串
	numStr := extractFirstNumber(rawSpec)
	if dn, ok := outerDiameterMap[numStr]; ok {
		return dn
	}

	return normalized
}

// extractFirstNumber 提取字符串中的第一个数字串
func extractFirstNumber(s string) string {
	var num strings.Builder
	started := false
	for _, r := range s {
		if r >= '0' && r <= '9' {
			num.WriteRune(r)
			started = true
		} else if started {
			break
		}
	}
	return num.String()
}

// ExtractThicknessRange 从规格中提取厚度范围
// 例如: "7.0-8.0" -> (7.0, 8.0)
// 例如: "4.0" -> (4.0, 4.0)
func ExtractThicknessRange(rawSpec string) (min float64, max float64) {
	thickness := ParseThickness(rawSpec)
	if thickness > 0 {
		return thickness, thickness
	}
	return 0, 0
}
