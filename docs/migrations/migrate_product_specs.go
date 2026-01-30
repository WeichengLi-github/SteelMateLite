package main

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"github.com/steelmate/lite/internal/model"
	"github.com/steelmate/lite/internal/util"
	"gorm.io/gorm"
)

// 数据迁移脚本：批量更新现有产品的结构化字段
// 运行方式: go run docs/migrations/migrate_product_specs.go

func main() {
	// 连接数据库
	db, err := gorm.Open(sqlite.Open("steelmate.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	// 执行 AutoMigrate 添加新字段
	if err := db.AutoMigrate(&model.Product{}, &model.OrderItem{}); err != nil {
		log.Fatalf("Failed to migrate: %v", err)
	}
	log.Println("Database schema migrated successfully")

	// 获取所有产品
	var products []model.Product
	if err := db.Find(&products).Error; err != nil {
		log.Fatalf("Failed to fetch products: %v", err)
	}

	log.Printf("Found %d products to migrate", len(products))

	// 批量更新
	for i := range products {
		p := &products[i]
		updated := false

		// 1. 填充 Category
		if p.Category == "" {
			p.Category = detectCategory(p.Name)
			updated = true
		}

		// 2. 填充 StandardSize
		if p.StandardSize == "" && p.Spec != "" {
			normalizer := util.GetNormalizer(p.Category)
			p.StandardSize = normalizer.NormalizeSize(p.Spec)
			updated = true
		}

		// 3. 填充 Thickness
		if p.Thickness == 0 && p.Spec != "" {
			p.Thickness = util.ParseThickness(p.Spec)
			updated = true
		}

		// 4. 填充 Attributes
		if p.Attributes == "" && p.Spec != "" {
			attrs := util.ExtractAttributes(p.Spec)
			if len(attrs) > 0 {
				// 转为 JSON 数组字符串
				p.Attributes = fmt.Sprintf("[\"%s\"]", joinWithQuotes(attrs))
				updated = true
			}
		}

		if updated {
			if err := db.Save(p).Error; err != nil {
				log.Printf("Failed to update product %d: %v", p.ID, err)
			} else {
				log.Printf("Updated product %d: %s -> Category=%s, Size=%s, Thickness=%.2f",
					p.ID, p.Name, p.Category, p.StandardSize, p.Thickness)
			}
		}
	}

	log.Println("Migration completed!")
}

// detectCategory 根据品名检测品类
func detectCategory(name string) string {
	keywords := map[string]string{
		"镀锌":  "galvanized_pipe",
		"焊管":  "welded_pipe",
		"无缝管": "seamless_pipe",
		"角钢":  "angle_steel",
		"槽钢":  "channel_steel",
		"工字钢": "i_beam",
		"螺纹钢": "rebar",
	}

	for kw, cat := range keywords {
		if contains(name, kw) {
			return cat
		}
	}
	return "other"
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func joinWithQuotes(strs []string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += "\",\""
		}
		result += s
	}
	return result
}
