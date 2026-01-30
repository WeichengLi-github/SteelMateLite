package util

import (
	"regexp"
	"strconv"
	"strings"
)

// ========================================
// 规格规范化工具
// 支持将不同写法的规格统一为标准格式
// ========================================

// SpecNormalizer 规格规范化策略接口
// 不同品类使用不同的规范化策略
type SpecNormalizer interface {
	// NormalizeSize 标准化尺寸（如 "1.5寸" → "DN40"）
	NormalizeSize(rawSize string) string
	// ParseThickness 提取厚度数值（mm）
	ParseThickness(spec string) float64
	// ExtractAttributes 提取属性标签
	ExtractAttributes(spec string) []string
	// CategoryCode 返回品类代码
	CategoryCode() string
}

// ========================================
// 规范化器工厂
// ========================================

var normalizerRegistry = map[string]SpecNormalizer{
	"galvanized_pipe": &GalvanizedPipeNormalizer{},
	"welded_pipe":     &GalvanizedPipeNormalizer{}, // 焊管与镀锌管规则相似
	"seamless_pipe":   &GalvanizedPipeNormalizer{}, // 无缝管与镀锌管外径规则相似
	"lined_pipe":      &GalvanizedPipeNormalizer{}, // 衬塑管与镀锌管规则相似
	"angle_steel":     &AngleSteelNormalizer{},
	"channel_steel":   &ChannelSteelNormalizer{},
	"i_steel":         &IBeamNormalizer{},
	"rebar":           &RebarNormalizer{},
}

// GetNormalizer 根据品类获取对应的规范化器
func GetNormalizer(category string) SpecNormalizer {
	if n, ok := normalizerRegistry[category]; ok {
		return n
	}
	// 默认返回通用规范化器
	return &DefaultNormalizer{}
}

// RegisterNormalizer 注册自定义规范化器（用于扩展）
func RegisterNormalizer(category string, normalizer SpecNormalizer) {
	normalizerRegistry[category] = normalizer
}

// ========================================
// 镀锌管规范化器 (galvanized_pipe)
// ========================================

// GalvanizedPipeNormalizer 镀锌管规格规范化器
type GalvanizedPipeNormalizer struct{}

// 尺寸映射表：各种写法 → DN标准
var galvanizedPipeSizeMap = map[string]string{
	// 1/2寸 = DN15 (外径 21mm)
	"0.5寸": "DN15", "0.5'": "DN15", "4分": "DN15", "dn15": "DN15", "15": "DN15", "21": "DN15", "21管": "DN15", "半寸": "DN15",
	// 3/4寸 = DN20 (外径 27mm)
	"0.75寸": "DN20", "6分": "DN20", "dn20": "DN20", "20": "DN20", "27": "DN20", "27管": "DN20", "3/4寸": "DN20",
	// 1寸 = DN25 (外径 34mm)
	"1寸": "DN25", "1'": "DN25", "dn25": "DN25", "25": "DN25", "32": "DN25", "32管": "DN25", "34": "DN25", "34管": "DN25",
	// 1.25寸 = DN32 (外径 42mm) - 也叫 1.2寸
	"1.25寸": "DN32", "1.2寸": "DN32", "dn32": "DN32", "42": "DN32", "42管": "DN32",
	// 1.5寸 = DN40 (外径 48mm)
	"1.5寸": "DN40", "1.5'": "DN40", "dn40": "DN40", "40": "DN40", "48": "DN40", "48管": "DN40",
	// 2寸 = DN50 (外径 60mm)
	"2寸": "DN50", "2'": "DN50", "dn50": "DN50", "50": "DN50", "60": "DN50", "60管": "DN50",
	// 2.5寸 = DN65 (外径 76mm)
	"2.5寸": "DN65", "2.5'": "DN65", "dn65": "DN65", "65": "DN65", "76": "DN65", "76管": "DN65",
	// 3寸 = DN80 (外径 89mm)
	"3寸": "DN80", "3'": "DN80", "dn80": "DN80", "80": "DN80", "89": "DN80", "89管": "DN80",
	// 4寸 = DN100 (外径 114mm)
	"4寸": "DN100", "4'": "DN100", "dn100": "DN100", "100": "DN100", "114": "DN100", "114管": "DN100",
	// 5寸 = DN125 (外径 140mm)
	"5寸": "DN125", "5'": "DN125", "dn125": "DN125", "125": "DN125", "140": "DN125", "140管": "DN125",
	// 6寸 = DN150 (外径 165mm)
	"6寸": "DN150", "6'": "DN150", "dn150": "DN150", "150": "DN150", "165": "DN150", "165管": "DN150",
	// 8寸 = DN200 (外径 219mm)
	"8寸": "DN200", "8'": "DN200", "dn200": "DN200", "200": "DN200", "219": "DN200", "219管": "DN200",
	// 10寸 = DN250 (外径 273mm)
	"10寸": "DN250", "10'": "DN250", "dn250": "DN250", "250": "DN250", "273": "DN250", "273管": "DN250",
	// 12寸 = DN300 (外径 325mm)
	"12寸": "DN300", "12'": "DN300", "dn300": "DN300", "300": "DN300", "325": "DN300", "325管": "DN300",
	// 14寸 = DN350 (外径 377mm)
	"14寸": "DN350", "dn350": "DN350", "350": "DN350", "377": "DN350", "377管": "DN350",
	// 16寸 = DN400 (外径 426mm)
	"16寸": "DN400", "dn400": "DN400", "400": "DN400", "426": "DN400", "426管": "DN400",
	// 18寸 = DN450 (外径 478mm)
	"18寸": "DN450", "dn450": "DN450", "450": "DN450", "478": "DN450", "478管": "DN450",
	// 20寸 = DN500 (外径 529mm)
	"20寸": "DN500", "dn500": "DN500", "500": "DN500", "529": "DN500", "529管": "DN500",
	// 24寸 = DN600 (外径 630mm)
	"24寸": "DN600", "dn600": "DN600", "600": "DN600", "630": "DN600", "630管": "DN600",
}

// 属性关键词
var galvanizedPipeAttrs = []string{
	"冷水", "热水", "消防", "燃气",
	"热镀", "冷镀", "电镀",
	"国标", "非标", "下差",
	"衬塑", "涂塑",
}

func (n *GalvanizedPipeNormalizer) CategoryCode() string {
	return "galvanized_pipe"
}

func (n *GalvanizedPipeNormalizer) NormalizeSize(rawSize string) string {
	// 清理输入
	raw := strings.TrimSpace(rawSize)
	rawLower := strings.ToLower(raw)

	// 1. 直接查表
	if dn, ok := galvanizedPipeSizeMap[raw]; ok {
		return dn
	}
	if dn, ok := galvanizedPipeSizeMap[rawLower]; ok {
		return dn
	}

	// 2. 尝试提取数字后查表
	//    例如 "DN40管" → 提取 "40" 或 "DN40"
	dnPattern := regexp.MustCompile(`(?i)(dn\d+)`)
	if matches := dnPattern.FindStringSubmatch(rawLower); len(matches) > 1 {
		return strings.ToUpper(matches[1])
	}

	// 3. 提取纯数字尝试匹配
	numPattern := regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*(?:寸|'|管)?$`)
	if matches := numPattern.FindStringSubmatch(raw); len(matches) > 1 {
		key := matches[1]
		if dn, ok := galvanizedPipeSizeMap[key]; ok {
			return dn
		}
		// 尝试带"寸"
		if dn, ok := galvanizedPipeSizeMap[key+"寸"]; ok {
			return dn
		}
	}

	// 4. 未匹配，返回原值（大写）
	return strings.ToUpper(raw)
}

func (n *GalvanizedPipeNormalizer) ParseThickness(spec string) float64 {
	return ParseThicknessFromSpec(spec)
}

func (n *GalvanizedPipeNormalizer) ExtractAttributes(spec string) []string {
	return ExtractAttributesFromSpec(spec, galvanizedPipeAttrs)
}

// ========================================
// 角钢规范化器 (angle_steel) - 预留接口
// ========================================

// AngleSteelNormalizer 角钢规格规范化器
type AngleSteelNormalizer struct{}

// 角钢尺寸映射表：号 → 边长x边长
var angleSteelSizeMap = map[string]string{
	// 2号角钢 = 20x20
	"2#": "20x20", "2号": "20x20", "20x20": "20x20", "20*20": "20x20",
	// 2.5号角钢 = 25x25
	"2.5#": "25x25", "2.5号": "25x25", "25x25": "25x25", "25*25": "25x25",
	// 3号角钢 = 30x30
	"3#": "30x30", "3号": "30x30", "30x30": "30x30", "30*30": "30x30",
	// 4号角钢 = 40x40
	"4#": "40x40", "4号": "40x40", "40x40": "40x40", "40*40": "40x40",
	// 5号角钢 = 50x50
	"5#": "50x50", "5号": "50x50", "50x50": "50x50", "50*50": "50x50",
	// 6.3号角钢 = 63x63
	"6.3#": "63x63", "6.3号": "63x63", "63x63": "63x63", "63*63": "63x63",
	// 7号角钢 = 70x70
	"7#": "70x70", "7号": "70x70", "70x70": "70x70", "70*70": "70x70",
	// 7.5号角钢 = 75x75
	"7.5#": "75x75", "7.5号": "75x75", "75x75": "75x75", "75*75": "75x75",
	// 8号角钢 = 80x80
	"8#": "80x80", "8号": "80x80", "80x80": "80x80", "80*80": "80x80",
	// 9号角钢 = 90x90
	"9#": "90x90", "9号": "90x90", "90x90": "90x90", "90*90": "90x90",
	// 10号角钢 = 100x100
	"10#": "100x100", "10号": "100x100", "100x100": "100x100", "100*100": "100x100",
	// 11号角钢 = 110x110
	"11#": "110x110", "11号": "110x110", "110x110": "110x110", "110*110": "110x110",
	// 12号角钢 = 125x125
	"12#": "125x125", "12号": "125x125", "125x125": "125x125", "125*125": "125x125",
	// 14号角钢 = 140x140
	"14#": "140x140", "14号": "140x140", "140x140": "140x140", "140*140": "140x140",
	// 16号角钢 = 160x160
	"16#": "160x160", "16号": "160x160", "160x160": "160x160", "160*160": "160x160",
	// 18号角钢 = 180x180
	"18#": "180x180", "18号": "180x180", "180x180": "180x180", "180*180": "180x180",
	// 20号角钢 = 200x200
	"20#": "200x200", "20号": "200x200", "200x200": "200x200", "200*200": "200x200",
}

var angleSteelAttrs = []string{
	"等边", "不等边",
	"Q235", "Q345", "Q355",
	"热轧", "冷轧",
	"国标", "非标",
}

func (n *AngleSteelNormalizer) CategoryCode() string {
	return "angle_steel"
}

func (n *AngleSteelNormalizer) NormalizeSize(rawSize string) string {
	raw := strings.TrimSpace(rawSize)
	rawLower := strings.ToLower(raw)

	if std, ok := angleSteelSizeMap[raw]; ok {
		return std
	}
	if std, ok := angleSteelSizeMap[rawLower]; ok {
		return std
	}

	// 尝试匹配 NxN 格式
	pattern := regexp.MustCompile(`(\d+)\s*[xX×]\s*(\d+)`)
	if matches := pattern.FindStringSubmatch(raw); len(matches) > 2 {
		return matches[1] + "x" + matches[2]
	}

	return raw
}

func (n *AngleSteelNormalizer) ParseThickness(spec string) float64 {
	return ParseThicknessFromSpec(spec)
}

func (n *AngleSteelNormalizer) ExtractAttributes(spec string) []string {
	return ExtractAttributesFromSpec(spec, angleSteelAttrs)
}

// ========================================
// 槽钢规范化器 (channel_steel)
// ========================================

// ChannelSteelNormalizer 槽钢规格规范化器
type ChannelSteelNormalizer struct{}

// 槽钢尺寸映射表：号 → 标准规格
var channelSteelSizeMap = map[string]string{
	// 5号槽钢 = 50mm高
	"5#": "5#", "5号": "5#", "50": "5#",
	// 6.3号槽钢 = 63mm高
	"6.3#": "6.3#", "6.3号": "6.3#", "63": "6.3#",
	// 8号槽钢 = 80mm高
	"8#": "8#", "8号": "8#", "80": "8#",
	// 10号槽钢 = 100mm高
	"10#": "10#", "10号": "10#", "100": "10#",
	// 12号槽钢 = 120mm高
	"12#": "12#", "12号": "12#", "120": "12#",
	// 14号槽钢 = 140mm高
	"14#": "14#", "14号": "14#", "14a": "14#", "14b": "14#", "140": "14#",
	// 16号槽钢 = 160mm高
	"16#": "16#", "16号": "16#", "16a": "16#", "16b": "16#", "160": "16#",
	// 18号槽钢 = 180mm高
	"18#": "18#", "18号": "18#", "18a": "18#", "18b": "18#", "180": "18#",
	// 20号槽钢 = 200mm高
	"20#": "20#", "20号": "20#", "20a": "20#", "20b": "20#", "200": "20#",
	// 22号槽钢 = 220mm高
	"22#": "22#", "22号": "22#", "22a": "22#", "22b": "22#", "220": "22#",
	// 25号槽钢 = 250mm高
	"25#": "25#", "25号": "25#", "25a": "25#", "25b": "25#", "250": "25#",
	// 28号槽钢 = 280mm高
	"28#": "28#", "28号": "28#", "28a": "28#", "28b": "28#", "280": "28#",
	// 30号槽钢 = 300mm高
	"30#": "30#", "30号": "30#", "30a": "30#", "30b": "30#", "300": "30#",
	// 32号槽钢 = 320mm高
	"32#": "32#", "32号": "32#", "32a": "32#", "32b": "32#", "320": "32#",
	// 36号槽钢 = 360mm高
	"36#": "36#", "36号": "36#", "36a": "36#", "36b": "36#", "360": "36#",
	// 40号槽钢 = 400mm高
	"40#": "40#", "40号": "40#", "40a": "40#", "40b": "40#", "400": "40#",
}

var channelSteelAttrs = []string{
	"Q235", "Q345", "Q355",
	"热轧", "冷轧",
	"国标", "非标",
	"轻型", "普通",
}

func (n *ChannelSteelNormalizer) CategoryCode() string {
	return "channel_steel"
}

func (n *ChannelSteelNormalizer) NormalizeSize(rawSize string) string {
	raw := strings.TrimSpace(rawSize)
	rawLower := strings.ToLower(raw)

	if std, ok := channelSteelSizeMap[raw]; ok {
		return std
	}
	if std, ok := channelSteelSizeMap[rawLower]; ok {
		return std
	}

	// 尝试匹配 N# 格式
	pattern := regexp.MustCompile(`(\d+(?:\.\d+)?)\s*[#号]?`)
	if matches := pattern.FindStringSubmatch(raw); len(matches) > 1 {
		return matches[1] + "#"
	}

	return raw
}

func (n *ChannelSteelNormalizer) ParseThickness(spec string) float64 {
	return ParseThicknessFromSpec(spec)
}

func (n *ChannelSteelNormalizer) ExtractAttributes(spec string) []string {
	return ExtractAttributesFromSpec(spec, channelSteelAttrs)
}

// ========================================
// 工字钢规范化器 (i_steel)
// ========================================

// IBeamNormalizer 工字钢规格规范化器
type IBeamNormalizer struct{}

// 工字钢尺寸映射表：号 → 标准规格
var iBeamSizeMap = map[string]string{
	// 10号工字钢 = 100mm高
	"10#": "10#", "10号": "10#", "100": "10#",
	// 12号工字钢 = 120mm高
	"12#": "12#", "12号": "12#", "120": "12#",
	// 14号工字钢 = 140mm高
	"14#": "14#", "14号": "14#", "140": "14#",
	// 16号工字钢 = 160mm高
	"16#": "16#", "16号": "16#", "160": "16#",
	// 18号工字钢 = 180mm高
	"18#": "18#", "18号": "18#", "180": "18#",
	// 20号工字钢 = 200mm高
	"20#": "20#", "20号": "20#", "20a": "20#", "20b": "20#", "200": "20#",
	// 22号工字钢 = 220mm高
	"22#": "22#", "22号": "22#", "220": "22#",
	// 25号工字钢 = 250mm高
	"25#": "25#", "25号": "25#", "25a": "25#", "25b": "25#", "250": "25#",
	// 28号工字钢 = 280mm高
	"28#": "28#", "28号": "28#", "28a": "28#", "28b": "28#", "280": "28#",
	// 30号工字钢 = 300mm高
	"30#": "30#", "30号": "30#", "300": "30#",
	// 32号工字钢 = 320mm高
	"32#": "32#", "32号": "32#", "32a": "32#", "32b": "32#", "32c": "32#", "320": "32#",
	// 36号工字钢 = 360mm高
	"36#": "36#", "36号": "36#", "360": "36#",
	// 40号工字钢 = 400mm高
	"40#": "40#", "40号": "40#", "40a": "40#", "40b": "40#", "40c": "40#", "400": "40#",
	// 45号工字钢 = 450mm高
	"45#": "45#", "45号": "45#", "45a": "45#", "45b": "45#", "45c": "45#", "450": "45#",
	// 50号工字钢 = 500mm高
	"50#": "50#", "50号": "50#", "50a": "50#", "50b": "50#", "50c": "50#", "500": "50#",
	// 56号工字钢 = 560mm高
	"56#": "56#", "56号": "56#", "56a": "56#", "56b": "56#", "56c": "56#", "560": "56#",
	// 63号工字钢 = 630mm高
	"63#": "63#", "63号": "63#", "63a": "63#", "63b": "63#", "63c": "63#", "630": "63#",
}

var iBeamAttrs = []string{
	"Q235", "Q345", "Q355",
	"热轧",
	"国标", "非标",
	"普通", "轻型", "宽翼缘", "窄翼缘",
}

func (n *IBeamNormalizer) CategoryCode() string {
	return "i_steel"
}

func (n *IBeamNormalizer) NormalizeSize(rawSize string) string {
	raw := strings.TrimSpace(rawSize)
	rawLower := strings.ToLower(raw)

	if std, ok := iBeamSizeMap[raw]; ok {
		return std
	}
	if std, ok := iBeamSizeMap[rawLower]; ok {
		return std
	}

	// 尝试匹配 N# 格式
	pattern := regexp.MustCompile(`(\d+)\s*[#号]?`)
	if matches := pattern.FindStringSubmatch(raw); len(matches) > 1 {
		return matches[1] + "#"
	}

	return raw
}

func (n *IBeamNormalizer) ParseThickness(spec string) float64 {
	return ParseThicknessFromSpec(spec)
}

func (n *IBeamNormalizer) ExtractAttributes(spec string) []string {
	return ExtractAttributesFromSpec(spec, iBeamAttrs)
}

// ========================================
// 螺纹钢规范化器 (rebar)
// ========================================

// RebarNormalizer 螺纹钢规格规范化器
type RebarNormalizer struct{}

// 螺纹钢尺寸映射表：直径
var rebarSizeMap = map[string]string{
	"6": "Φ6", "φ6": "Φ6", "Φ6": "Φ6", "6mm": "Φ6",
	"8": "Φ8", "φ8": "Φ8", "Φ8": "Φ8", "8mm": "Φ8",
	"10": "Φ10", "φ10": "Φ10", "Φ10": "Φ10", "10mm": "Φ10",
	"12": "Φ12", "φ12": "Φ12", "Φ12": "Φ12", "12mm": "Φ12",
	"14": "Φ14", "φ14": "Φ14", "Φ14": "Φ14", "14mm": "Φ14",
	"16": "Φ16", "φ16": "Φ16", "Φ16": "Φ16", "16mm": "Φ16",
	"18": "Φ18", "φ18": "Φ18", "Φ18": "Φ18", "18mm": "Φ18",
	"20": "Φ20", "φ20": "Φ20", "Φ20": "Φ20", "20mm": "Φ20",
	"22": "Φ22", "φ22": "Φ22", "Φ22": "Φ22", "22mm": "Φ22",
	"25": "Φ25", "φ25": "Φ25", "Φ25": "Φ25", "25mm": "Φ25",
	"28": "Φ28", "φ28": "Φ28", "Φ28": "Φ28", "28mm": "Φ28",
	"32": "Φ32", "φ32": "Φ32", "Φ32": "Φ32", "32mm": "Φ32",
	"36": "Φ36", "φ36": "Φ36", "Φ36": "Φ36", "36mm": "Φ36",
	"40": "Φ40", "φ40": "Φ40", "Φ40": "Φ40", "40mm": "Φ40",
}

var rebarAttrs = []string{
	"HRB335", "HRB400", "HRB500",
	"三级钢", "四级钢",
	"盘螺", "直条",
}

func (n *RebarNormalizer) CategoryCode() string {
	return "rebar"
}

func (n *RebarNormalizer) NormalizeSize(rawSize string) string {
	raw := strings.TrimSpace(rawSize)
	rawLower := strings.ToLower(raw)

	if std, ok := rebarSizeMap[raw]; ok {
		return std
	}
	if std, ok := rebarSizeMap[rawLower]; ok {
		return std
	}

	// 尝试匹配 Φ/φ + 数字 格式
	pattern := regexp.MustCompile(`[Φφ]?\s*(\d+)`)
	if matches := pattern.FindStringSubmatch(raw); len(matches) > 1 {
		return "Φ" + matches[1]
	}

	return raw
}

func (n *RebarNormalizer) ParseThickness(spec string) float64 {
	// 螺纹钢没有厚度概念，返回0
	return 0
}

func (n *RebarNormalizer) ExtractAttributes(spec string) []string {
	return ExtractAttributesFromSpec(spec, rebarAttrs)
}

// ========================================
// 默认规范化器（通用）
// ========================================

// DefaultNormalizer 默认规格规范化器
type DefaultNormalizer struct{}

func (n *DefaultNormalizer) CategoryCode() string {
	return "default"
}

func (n *DefaultNormalizer) NormalizeSize(rawSize string) string {
	return strings.TrimSpace(rawSize)
}

func (n *DefaultNormalizer) ParseThickness(spec string) float64 {
	return ParseThicknessFromSpec(spec)
}

func (n *DefaultNormalizer) ExtractAttributes(spec string) []string {
	return nil
}

// ========================================
// 通用工具函数
// ========================================

// ParseThicknessFromSpec 从规格字符串中提取厚度（mm）
// 支持格式：
//   - "DN40 x 2.75"
//   - "2.75mm"
//   - "壁厚2.75"
//   - "DN40*2.75"
func ParseThicknessFromSpec(spec string) float64 {
	if spec == "" {
		return 0
	}

	spec = strings.ToLower(spec)

	// 模式1: "x 2.75" 或 "* 2.75" 或 "× 2.75"
	crossPattern := regexp.MustCompile(`[x*×]\s*(\d+(?:\.\d+)?)\s*(?:mm)?`)
	if matches := crossPattern.FindStringSubmatch(spec); len(matches) > 1 {
		if v, err := strconv.ParseFloat(matches[1], 64); err == nil {
			return v
		}
	}

	// 模式2: "2.75mm" 或 "2.75 mm"
	mmPattern := regexp.MustCompile(`(\d+(?:\.\d+)?)\s*mm`)
	if matches := mmPattern.FindStringSubmatch(spec); len(matches) > 1 {
		if v, err := strconv.ParseFloat(matches[1], 64); err == nil {
			return v
		}
	}

	// 模式3: "壁厚2.75" 或 "厚度2.75"
	thicknessPattern := regexp.MustCompile(`(?:壁厚|厚度|厚)\s*(\d+(?:\.\d+)?)`)
	if matches := thicknessPattern.FindStringSubmatch(spec); len(matches) > 1 {
		if v, err := strconv.ParseFloat(matches[1], 64); err == nil {
			return v
		}
	}

	return 0
}

// ExtractAttributesFromSpec 从规格字符串中提取属性
func ExtractAttributesFromSpec(spec string, keywords []string) []string {
	if spec == "" {
		return nil
	}

	var attrs []string
	specLower := strings.ToLower(spec)

	for _, kw := range keywords {
		if strings.Contains(specLower, strings.ToLower(kw)) {
			attrs = append(attrs, kw)
		}
	}

	return attrs
}

// ========================================
// 便捷函数（向后兼容）
// ========================================

// NormalizeSpec 标准化尺寸（使用镀锌管策略）
// 这是一个便捷函数，直接使用镀锌管规范化器
func NormalizeSpec(rawSize string) string {
	return GetNormalizer("galvanized_pipe").NormalizeSize(rawSize)
}

// ParseThickness 解析厚度（便捷函数）
func ParseThickness(spec string) float64 {
	return ParseThicknessFromSpec(spec)
}

// ExtractAttributes 提取属性（使用镀锌管策略）
func ExtractAttributes(spec string) []string {
	return GetNormalizer("galvanized_pipe").ExtractAttributes(spec)
}

// ========================================
// 结构化规格表示
// ========================================

// StructuredSpec 结构化规格
type StructuredSpec struct {
	Category     string   `json:"category"`      // 品类代码
	StandardSize string   `json:"standard_size"` // 标准化尺寸
	Thickness    float64  `json:"thickness"`     // 厚度(mm)
	Attributes   []string `json:"attributes"`    // 属性标签
	RawSpec      string   `json:"raw_spec"`      // 原始规格字符串
}

// ParseStructuredSpec 将原始规格字符串解析为结构化规格
func ParseStructuredSpec(category, rawSpec string) *StructuredSpec {
	normalizer := GetNormalizer(category)

	return &StructuredSpec{
		Category:     category,
		StandardSize: normalizer.NormalizeSize(rawSpec),
		Thickness:    normalizer.ParseThickness(rawSpec),
		Attributes:   normalizer.ExtractAttributes(rawSpec),
		RawSpec:      rawSpec,
	}
}

// MatchScore 计算与另一个规格的匹配分数
func (s *StructuredSpec) MatchScore(other *StructuredSpec) float64 {
	if s == nil || other == nil {
		return 0
	}

	var score float64

	// 1. 尺寸匹配（权重最高）
	if s.StandardSize != "" && s.StandardSize == other.StandardSize {
		score += 0.5
	}

	// 2. 厚度匹配（允许 ±0.05mm 误差）
	if s.Thickness > 0 && other.Thickness > 0 {
		diff := s.Thickness - other.Thickness
		if diff < 0 {
			diff = -diff
		}
		if diff <= 0.05 {
			score += 0.35
		} else if diff <= 0.25 {
			score += 0.15 // 部分匹配
		}
	}

	// 3. 属性匹配
	if len(s.Attributes) > 0 && len(other.Attributes) > 0 {
		matchCount := 0
		for _, a := range s.Attributes {
			for _, b := range other.Attributes {
				if strings.EqualFold(a, b) {
					matchCount++
					break
				}
			}
		}
		if matchCount > 0 {
			attrScore := float64(matchCount) / float64(max(len(s.Attributes), len(other.Attributes)))
			score += 0.15 * attrScore
		}
	}

	return score
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
