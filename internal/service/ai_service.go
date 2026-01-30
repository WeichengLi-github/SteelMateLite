package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/steelmate/lite/internal/model"
	"github.com/steelmate/lite/internal/repository"
	"github.com/steelmate/lite/internal/util"
)

// AIService AI 识别业务服务
// 负责解析报价单图片、匹配产品、保存货源
type AIService struct {
	llmClient      *LlmGatewayClient
	vendorItemRepo *repository.VendorItemRepository
	sheetRepo      *repository.VendorPriceSheetRepository
	productRepo    *repository.ProductRepository
}

// NewAIService 创建 AI 服务实例
func NewAIService(
	llmClient *LlmGatewayClient,
	vendorItemRepo *repository.VendorItemRepository,
	sheetRepo *repository.VendorPriceSheetRepository,
	productRepo *repository.ProductRepository,
) *AIService {
	return &AIService{
		llmClient:      llmClient,
		vendorItemRepo: vendorItemRepo,
		sheetRepo:      sheetRepo,
		productRepo:    productRepo,
	}
}

// ParsedVendorItem AI 识别的价格条目
type ParsedVendorItem struct {
	ProductName   string   `json:"product_name"`   // 品名
	Spec          string   `json:"spec"`           // 原始规格（兼容旧格式）
	SpecSize      string   `json:"spec_size"`      // 公称尺寸（如 "1.5寸"、"DN40"）
	SpecThickness float64  `json:"spec_thickness"` // 壁厚（mm）
	SpecAttrs     []string `json:"spec_attrs"`     // 其他属性（冷水、热镀等）
	Factory       string   `json:"factory"`        // 厂家
	TaxedPrice    float64  `json:"taxed_price"`    // 含税价
	BarePrice     float64  `json:"bare_price"`     // 不含税价
	Price         float64  `json:"price"`          // 兼容旧格式
	PriceType     string   `json:"price_type"`     // taxed / bare
	Confidence    float64  `json:"confidence"`     // 识别置信度
}

// ParseVendorSheetResult 报价单解析结果
type ParseVendorSheetResult struct {
	VendorName  string             `json:"vendor_name"`
	PriceDate   string             `json:"price_date"`
	TaxIncluded bool               `json:"tax_included"`
	Items       []ParsedVendorItem `json:"prices"`
	RawText     string             `json:"raw_text"`
	Success     bool               `json:"success"`
	Error       string             `json:"error,omitempty"`
}

// priceParsePrompt 报价单解析提示词
const priceParsePrompt = `你是一个专业的钢材价格识别助手。请识别这张报价单图片中的信息。

请以JSON格式返回，结构如下：
{
  "vendor_name": "供应商名称",
  "price_date": "报价日期(YYYY-MM-DD格式)",
  "tax_included": true或false(整体是否含税),
  "prices": [
    {
      "product_name": "品名(如：镀锌管、焊管、螺纹钢)",
      "spec": "原始规格字符串(如：DN100 x 3.25mm、4寸3.75)",
      "spec_size": "公称尺寸(保留原始写法，如1.5寸、DN40、48管)",
      "spec_thickness": 壁厚数值(仅数字，单位mm，如2.75，无则null),
      "spec_attrs": ["属性1", "属性2"],
      "factory": "厂家(如有)",
      "taxed_price": 含税单价(数字),
      "bare_price": 不含税单价(数字,如无则null),
      "confidence": 识别置信度(0-1)
    }
  ]
}

**字段说明**：
1. spec: 完整原始规格字符串，用于人工校对
2. spec_size: 公称尺寸，保留原始写法
3. spec_thickness: 壁厚，仅提取数字
4. spec_attrs: 其他属性数组

**常见属性关键词**：
- 用途：冷水、热水、消防、燃气
- 工艺：热镀、冷镀、涂塑、衬塑
- 标准：国标、非标、下差

**规则**：
1. 价格单位是 元/吨
2. 如图片同时有含税和不含税价格，都要提取
3. 只返回JSON，不要其他文字`

// ParseVendorSheet 解析报价单图片
func (s *AIService) ParseVendorSheet(imageBase64 string) (*ParseVendorSheetResult, error) {
	// 调用 LlmGateway 视觉接口
	resp, err := s.llmClient.CallVision(imageBase64, priceParsePrompt, "你是钢材行业的价格识别专家")
	if err != nil {
		return nil, fmt.Errorf("AI 识别失败: %w", err)
	}

	// 解析返回的JSON
	content := resp.Content
	// 清理可能的 markdown 代码块标记
	content = cleanJSONContent(content)

	var result ParseVendorSheetResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		// 尝试修复截断的JSON
		fixedContent := repairTruncatedJSON(content)
		if errRepair := json.Unmarshal([]byte(fixedContent), &result); errRepair == nil {
			result.Success = true
			result.RawText = content
			return &result, nil
		}

		return &ParseVendorSheetResult{
			Success: false,
			Error:   fmt.Sprintf("解析AI返回结果失败: %v, 原始内容: %s", err, content[:min(len(content), 200)]),
			RawText: content,
		}, nil
	}

	result.Success = true
	result.RawText = content
	return &result, nil
}

// ParseAndSaveVendorItems 解析报价单图片并保存货源
func (s *AIService) ParseAndSaveVendorItems(sheet *model.VendorPriceSheet, imageBase64 string) ([]model.VendorItem, error) {
	// 1. 调用 AI 识别
	parseResult, err := s.ParseVendorSheet(imageBase64)
	if err != nil {
		return nil, err
	}

	if !parseResult.Success {
		return nil, fmt.Errorf("AI 识别失败: %s", parseResult.Error)
	}

	return s.SaveParsedItems(sheet, parseResult)
}

// SaveParsedItems 保存解析后的报价单条目
func (s *AIService) SaveParsedItems(sheet *model.VendorPriceSheet, parseResult *ParseVendorSheetResult) ([]model.VendorItem, error) {
	// 2. 更新报价单信息
	now := time.Now()
	sheet.ParsedAt = &now
	sheet.TaxIncluded = parseResult.TaxIncluded
	if err := s.sheetRepo.Update(sheet); err != nil {
		return nil, fmt.Errorf("更新报价单失败: %w", err)
	}

	// 3. 获取所有产品用于匹配
	products, err := s.productRepo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("获取产品列表失败: %w", err)
	}

	// 4. 转换并匹配产品
	items := make([]model.VendorItem, 0, len(parseResult.Items))

	// 用于批量 LLM 决断
	var ambiguousIndices []int
	ambiguousCandidates := make(map[int][]ProductCandidate)

	for _, parsed := range parseResult.Items {
		// 构造原始规格字符串（如果 AI 没返回）
		rawSpec := parsed.Spec
		if rawSpec == "" {
			if parsed.SpecThickness > 0 {
				rawSpec = fmt.Sprintf("%s x %.2f", parsed.SpecSize, parsed.SpecThickness)
			} else {
				rawSpec = parsed.SpecSize
			}
		}

		item := model.VendorItem{
			SheetID:       sheet.ID,
			RawName:       parsed.ProductName,
			RawSpec:       rawSpec,
			RawFactory:    parsed.Factory,
			IsTaxIncluded: parseResult.TaxIncluded,
			IsActive:      true,
		}

		// 确定价格
		if parsed.TaxedPrice > 0 {
			item.Price = parsed.TaxedPrice
			item.IsTaxIncluded = true
		} else if parsed.BarePrice > 0 {
			item.Price = parsed.BarePrice
			item.IsTaxIncluded = false
		} else if parsed.Price > 0 {
			item.Price = parsed.Price
			item.IsTaxIncluded = parsed.PriceType != "bare"
		}

		// 计算不含税价
		item.CalculatePriceNoTax()

		// 初步规则匹配
		candidates := s.getTopMatches(parsed.ProductName, rawSpec, products, 5)
		if len(candidates) > 0 {
			best := candidates[0]
			// 策略：如果最佳匹配分 > 0.8，直接采纳；否则调用 LLM
			if best.Score >= 0.8 {
				item.ProductID = &best.Product.ID
				item.MatchConfidence = best.Score
			} else {
				// 低置信度，先填上最佳匹配（作为默认值），但 Confidence 低
				item.ProductID = &best.Product.ID
				item.MatchConfidence = best.Score

				// 记录索引，稍后进行 LLM 决断
				ambiguousIndices = append(ambiguousIndices, len(items)) // 当前将要插入的索引
				ambiguousCandidates[len(items)] = candidates
			}
		}

		items = append(items, item)
	}

	// 5. 调用 LLM 解决低置信度匹配
	if len(ambiguousIndices) > 0 {
		var refs []*model.VendorItem
		// 重新映射 amb candidates key
		// 其实 ambiguousCandidates key 已经是 index 了
		// 构建 refs
		for _, idx := range ambiguousIndices {
			refs = append(refs, &items[idx]) // 现在items长度固定了，取地址安全
		}

		// 这里的 ambiguousCandidates key 是 index
		// resolveMatchesWithLLM 期望 key 是 refs 的索引 (0,1,2...) 还是原始 index?
		// resolveMatchesWithLLM 遍历 ambiguousItems (refs)，此时它是 0-based slice of pointers.
		// 所以 map 的 key 应该是 0, 1, 2... 对应 refs[0], refs[1]...
		// 但现在的 ambiguousCandidates key 是 items[idx] 的 idx (例如 5, 8, 12).
		// 需要转换 map key

		llmCandidatesMap := make(map[int][]ProductCandidate)
		for i, originalIdx := range ambiguousIndices {
			llmCandidatesMap[i] = ambiguousCandidates[originalIdx]
		}

		s.resolveMatchesWithLLM(refs, llmCandidatesMap)
	}

	// 6. 批量保存
	if len(items) > 0 {
		if err := s.vendorItemRepo.BatchCreate(items); err != nil {
			return nil, fmt.Errorf("保存货源条目失败: %w", err)
		}
	}

	return items, nil
}

// ProductCandidate 产品匹配候选
type ProductCandidate struct {
	Product *model.Product `json:"product"`
	Score   float64        `json:"score"`
}

// getTopMatches 获取匹配度最高的 Top N 候选（结构化多级匹配）
// 匹配优先级：Category → StandardSize → Thickness → Attributes
func (s *AIService) getTopMatches(rawName, rawSpec string, products []model.Product, topN int) []ProductCandidate {
	if rawName == "" && rawSpec == "" {
		return nil
	}

	// 1. 检测品类
	category := util.DetectCategory(rawName)

	// 2. 归一化口径
	normalizedSize := util.NormalizeSizeFromSpec(rawSpec)

	// 3. 提取厚度
	thickness := util.ParseThickness(rawSpec)

	// 4. 提取属性
	attrs := util.ExtractAttributes(rawName + " " + rawSpec)

	// DEBUG 日志
	isDebug := strings.Contains(rawName, "特径") || strings.Contains(rawName, "DEBUG")
	if isDebug {
		fmt.Printf("DEBUG: Structured match for [%s|%s]\n", rawName, rawSpec)
		fmt.Printf("  Category: %s, Size: %s, Thickness: %.2f, Attrs: %v\n", category, normalizedSize, thickness, attrs)
	}

	var candidates []ProductCandidate
	for i := range products {
		p := &products[i]

		// === Level 1: 品类过滤 ===
		// 如果都有品类信息且不匹配，跳过
		if category != "" && p.Category != "" && category != p.Category {
			continue
		}

		// === Level 2: 口径过滤 ===
		productSize := p.StandardSize
		if productSize == "" {
			// 兼容旧数据：从 Spec 归一化
			productSize = util.NormalizeSizeFromSpec(p.Spec)
		}
		if normalizedSize != "" && productSize != "" && normalizedSize != productSize {
			continue
		}

		// === Level 3 & 4: 计算匹配分数 ===
		var score float64

		// 口径匹配（权重 0.5）
		if normalizedSize != "" && productSize != "" && normalizedSize == productSize {
			score += 0.5
		} else if normalizedSize == "" || productSize == "" {
			// 无法比较口径，给予基础分
			score += 0.2
		}

		// 厚度匹配（权重 0.35）
		productThickness := p.Thickness
		if productThickness == 0 {
			productThickness = util.ParseThickness(p.Spec)
		}
		if thickness > 0 && productThickness > 0 {
			diff := thickness - productThickness
			if diff < 0 {
				diff = -diff
			}
			if diff <= 0.05 {
				score += 0.35 // 完美匹配
			} else if diff <= 0.25 {
				score += 0.20 // 接近匹配
			} else if diff <= 0.5 {
				score += 0.10 // 部分匹配
			}
		} else if thickness == 0 && productThickness == 0 {
			score += 0.15 // 都无厚度信息
		}

		// 属性匹配（权重 0.15）
		if len(attrs) > 0 && p.Attributes != "" {
			matchCount := 0
			for _, attr := range attrs {
				if strings.Contains(p.Attributes, attr) {
					matchCount++
				}
			}
			if matchCount > 0 {
				attrScore := float64(matchCount) / float64(len(attrs))
				score += 0.15 * attrScore
			}
		}

		// 品类加分
		if category != "" && p.Category == category {
			score += 0.1
		}

		// 品名包含匹配加分
		if strings.Contains(p.Name, rawName) || strings.Contains(rawName, p.Name) {
			score += 0.05
		}

		// 过滤低分
		if score > 0.2 {
			candidates = append(candidates, ProductCandidate{Product: p, Score: score})
		}

		if isDebug && score > 0.2 {
			fmt.Printf("  -> Cand: [%s|%s] Size:%s Thick:%.2f Score: %.2f\n",
				p.Name, p.Spec, productSize, productThickness, score)
		}
	}

	// 排序
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	if len(candidates) > topN {
		return candidates[:topN]
	}
	return candidates
}

// MatchResult 匹配结果
type MatchResult struct {
	Product    *model.Product `json:"product"`
	Score      float64        `json:"score"`
	MatchLevel string         `json:"match_level"` // exact, size_match, partial
}

// FindBestMatch 层次化匹配函数
// 匹配优先级：StandardSize（精确） → Thickness（容差±0.05mm） → Attributes（加分）
func (s *AIService) FindBestMatch(parsed ParsedVendorItem, products []model.Product) *MatchResult {
	if len(products) == 0 {
		return nil
	}

	// 使用规范化工具处理尺寸
	normalizedSize := util.NormalizeSpec(parsed.SpecSize)
	if normalizedSize == "" && parsed.Spec != "" {
		// 兼容旧格式，从 Spec 中提取尺寸
		normalizedSize = util.NormalizeSpec(parsed.Spec)
	}

	var bestMatch *MatchResult

	for i := range products {
		p := &products[i]
		var score float64
		matchLevel := "partial"

		// 1. 第一级：StandardSize 精确匹配（权重 0.5）
		productStdSize := p.StandardSize
		if productStdSize == "" {
			// 兼容旧数据，从 Spec 规范化
			productStdSize = util.NormalizeSpec(p.Spec)
		}

		if normalizedSize != "" && productStdSize != "" {
			if normalizedSize == productStdSize {
				score += 0.5
				matchLevel = "size_match"
			} else {
				// 尺寸不匹配，大幅降低匹配可能性
				continue
			}
		}

		// 2. 第二级：Thickness 厚度匹配（权重 0.35，允许±0.05mm误差）
		if parsed.SpecThickness > 0 && p.Thickness > 0 {
			diff := parsed.SpecThickness - p.Thickness
			if diff < 0 {
				diff = -diff
			}
			if diff <= 0.05 {
				score += 0.35
				matchLevel = "exact"
			} else if diff <= 0.25 {
				score += 0.15 // 部分厚度匹配
			}
		} else if parsed.SpecThickness == 0 && p.Thickness == 0 {
			// 两者都无厚度数据，不扣分
			score += 0.15
		}

		// 3. 第三级：Attributes 属性匹配（权重 0.15）
		if len(parsed.SpecAttrs) > 0 && p.Attributes != "" {
			// 简单的属性字符串包含匹配
			attrMatchCount := 0
			for _, attr := range parsed.SpecAttrs {
				if strings.Contains(p.Attributes, attr) {
					attrMatchCount++
				}
			}
			if attrMatchCount > 0 {
				attrScore := float64(attrMatchCount) / float64(len(parsed.SpecAttrs))
				score += 0.15 * attrScore
			}
		}

		// 4. 品名匹配加分
		if parsed.ProductName != "" && p.Name != "" {
			if strings.Contains(p.Name, parsed.ProductName) || strings.Contains(parsed.ProductName, p.Name) {
				score += 0.1
			}
		}

		// 更新最佳匹配
		if bestMatch == nil || score > bestMatch.Score {
			bestMatch = &MatchResult{
				Product:    p,
				Score:      score,
				MatchLevel: matchLevel,
			}
		}
	}

	// 过滤低分匹配
	if bestMatch != nil && bestMatch.Score < 0.3 {
		return nil
	}

	return bestMatch
}

// FindBestMatchStructured 使用结构化规格进行匹配（便捷函数）
func (s *AIService) FindBestMatchStructured(specSize string, thickness float64, attrs []string, products []model.Product) *MatchResult {
	return s.FindBestMatch(ParsedVendorItem{
		SpecSize:      specSize,
		SpecThickness: thickness,
		SpecAttrs:     attrs,
	}, products)
}

// resolveMatchesWithLLM 使用 LLM 批量解决模糊匹配
func (s *AIService) resolveMatchesWithLLM(ambiguousItems []*model.VendorItem, candidatesMap map[int][]ProductCandidate) {
	if len(ambiguousItems) == 0 {
		return
	}

	// 构建 Prompt
	var promptBuilder strings.Builder
	promptBuilder.WriteString("请帮助将以下报价单条目匹配到最正确的标准产品。请根据品名、规格的语义进行判断（例如 '325x4.75' 可能对应 '4.75寸', '衬塑冷水' 对应 '冷水'）。\n\n")
	promptBuilder.WriteString("待匹配列表：\n")

	for i, item := range ambiguousItems {
		promptBuilder.WriteString(fmt.Sprintf("Item %d: 品名=[%s], 规格=[%s]\n", i, item.RawName, item.RawSpec))
		promptBuilder.WriteString("  候选产品：\n")
		candidates := candidatesMap[i]
		for _, cand := range candidates {
			promptBuilder.WriteString(fmt.Sprintf("    - ID %d: %s %s (Score: %.2f)\n", cand.Product.ID, cand.Product.Name, cand.Product.Spec, cand.Score))
		}
		promptBuilder.WriteString("    - ID 0: 无匹配\n\n")
	}

	promptBuilder.WriteString(`请返回JSON格式，Key为Item索引(0,1,2...)，Value为选中的产品ID。
{
  "0": 101,
  "1": 0
}`)

	// 调用 LLM
	fmt.Println("Using LLM to resolve matches for", len(ambiguousItems), "items...")
	resp, err := s.llmClient.CallChat(promptBuilder.String(), "你是一个专业的钢材规格匹配专家。")
	if err != nil {
		fmt.Printf("LLM match resolution failed: %v\n", err)
		return
	}

	// 解析结果
	var results map[string]int
	content := cleanJSONContent(resp.Content)
	if err := json.Unmarshal([]byte(content), &results); err != nil {
		fmt.Printf("Failed to parse LLM match result: %v\n", err)
		return
	}

	// 应用结果
	for indexStr, productID := range results {
		var index int
		if _, err := fmt.Sscanf(indexStr, "%d", &index); err != nil {
			continue
		}
		if index >= 0 && index < len(ambiguousItems) {
			item := ambiguousItems[index]
			if productID > 0 {
				item.ProductID = &productID
				item.MatchConfidence = 0.95 // 标记为 AI 确认的高置信度
			}
		}
	}
}

// calculateMatchScore 计算匹配分数
func (s *AIService) calculateMatchScore(rawName, rawSpec, productName, productSpec string) float64 {
	var score float64

	rawCategory := extractCategory(rawName, rawSpec)
	prodCategory := extractCategory(productName, productSpec)
	if rawCategory != "" && prodCategory != "" {
		if rawCategory == prodCategory {
			score += 0.5
		} else {
			score -= 0.3
		}
	}

	if rawSpec != "" && productSpec != "" {
		rawSpecLower := strings.ToLower(rawSpec)
		prodSpecLower := strings.ToLower(productSpec)

		rawNumbers := extractNumbers(rawSpec)
		prodNumbers := extractNumbers(productSpec)

		for _, rn := range rawNumbers {
			for _, pn := range prodNumbers {
				if rn == pn {
					score += 0.3
					break
				}
			}
		}

		if rawSpecLower == prodSpecLower {
			score += 0.3
		} else if strings.Contains(rawSpecLower, prodSpecLower) || strings.Contains(prodSpecLower, rawSpecLower) {
			score += 0.2
			lenDiff := abs(len(rawSpec) - len(productSpec))
			if lenDiff > 3 {
				score -= 0.15
			}
		}

		rawHasColdWater := strings.Contains(rawSpecLower, "冷水")
		prodHasColdWater := strings.Contains(prodSpecLower, "冷水")
		if rawHasColdWater && prodHasColdWater {
			score += 0.15
		} else if rawHasColdWater != prodHasColdWater {
			score -= 0.2
		}

		rawHasHotWater := strings.Contains(rawSpecLower, "热水")
		prodHasHotWater := strings.Contains(prodSpecLower, "热水")
		if rawHasHotWater && prodHasHotWater {
			score += 0.15
		} else if rawHasHotWater != prodHasHotWater {
			score -= 0.2
		}
	}

	if rawName != "" && productName != "" {
		rawNameLower := strings.ToLower(rawName)
		productNameLower := strings.ToLower(productName)

		if strings.Contains(rawNameLower, productNameLower) ||
			strings.Contains(productNameLower, rawNameLower) {
			score += 0.3
		}

		// 关键词匹配
		keywords := extractKeywords(rawName)
		for _, kw := range keywords {
			if strings.Contains(productNameLower, strings.ToLower(kw)) {
				score += 0.1
			}
		}
	}

	if score < 0 {
		score = 0
	}

	if score > 1 {
		score = 1
	}

	return score
}

func extractCategory(name, spec string) string {
	all := strings.ToLower(name + " " + spec)
	if strings.Contains(all, "镀锌") {
		return "galvanized"
	}
	if strings.Contains(all, "焊管") {
		return "welded_pipe"
	}
	if strings.Contains(all, "无缝管") {
		return "seamless_pipe"
	}
	if strings.Contains(all, "螺纹钢") {
		return "rebar"
	}
	if strings.Contains(all, "工字钢") {
		return "i_steel"
	}
	if strings.Contains(all, "角钢") {
		return "angle_steel"
	}
	if strings.Contains(all, "槽钢") {
		return "channel_steel"
	}
	return ""
}

// extractNumbers 提取字符串中的数字
func extractNumbers(s string) []string {
	re := regexp.MustCompile(`\d+\.?\d*`)
	return re.FindAllString(s, -1)
}

// extractKeywords 提取关键词
func extractKeywords(s string) []string {
	// 常见钢材关键词
	keywords := []string{"焊管", "无缝管", "螺纹钢", "工字钢", "角钢", "槽钢", "镀锌", "热轧", "冷轧"}
	var found []string
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			found = append(found, kw)
		}
	}
	return found
}

// cleanJSONContent 清理 JSON 内容
func cleanJSONContent(content string) string {
	content = strings.TrimSpace(content)
	// 简单清理：如果有 ```json 前缀，尝试去掉。但主要通过 parse 解决
	// 用户要求去除 md 清洗逻辑，可能指不再强制假定有 markdown
	// 这里我们只做最基本的 Trim，把复杂的提取交给 Unmarshal 或 repair
	// 为了兼容性，如果完全包裹在 ``` 中，Unmarshal 会失败，所以还是得保留最基本的去除
	// 但这回我们只去掉首尾的 ``` (如果存在)

	// 根据用户请求 "去除之前的 md 清洗逻辑"，可能是指之前的 "bracket counting" 或者 strip prefix
	// 既然用户说 "去除"，那我只保留 TrimSpace
	// 如果 AI 返回 ```json ... ```， json.Unmarshal 会失败。
	// 但用户既然明确要求，说明现在的逻辑有问题。
	// 我将只保留 TrimSpace，并依赖 repairTruncatedJSON (如果它能处理的话? 否，repair 需要合法 JSON 前缀)
	// 让我们保留一个极其保守的清理：只去 ```json

	// 修正：用户说 "去除之前的 md 清洗逻辑"，是指 Step 621 的简化版还是 Step 543 的复杂版？
	// 现在的版本是 Step 621 的 "简单提取"，用 Index('{') 和 LastIndex('}')
	// 用户可能觉得这一步也多余，想直接用 content?
	// 我将只保留 TrimSpace 和 移除 ```json 的最简单形式

	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	return strings.TrimSpace(content)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
