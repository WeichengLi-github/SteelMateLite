package repository

import (
	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// seedProducts 预置常用钢材规格
// 参考文档：docs/PRD.md § 2.1
func seedProducts(db *gorm.DB) error {
	// 检查是否已经预置过数据
	var count int64
	db.Model(&model.Product{}).Count(&count)
	if count > 0 {
		return nil // 已有数据,跳过预置
	}

	products := []model.Product{
		// 螺纹钢系列
		{Name: "螺纹钢", Spec: "φ6", WeightPerUnit: 0.222, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ8", WeightPerUnit: 0.395, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ10", WeightPerUnit: 0.617, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ12", WeightPerUnit: 0.888, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ14", WeightPerUnit: 1.21, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ16", WeightPerUnit: 1.58, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ18", WeightPerUnit: 2.0, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ20", WeightPerUnit: 2.47, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ22", WeightPerUnit: 2.98, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "螺纹钢", Spec: "φ25", WeightPerUnit: 3.85, Unit: "吨", DefaultTaxRate: 0.13},

		// 工字钢系列
		{Name: "工字钢", Spec: "10#", WeightPerUnit: 10.0, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "工字钢", Spec: "12#", WeightPerUnit: 11.261, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "工字钢", Spec: "14#", WeightPerUnit: 14.3, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "工字钢", Spec: "16#", WeightPerUnit: 17.9, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "工字钢", Spec: "18#", WeightPerUnit: 21.4, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "工字钢", Spec: "20#", WeightPerUnit: 27.9, Unit: "吨", DefaultTaxRate: 0.13},

		// 槽钢系列
		{Name: "槽钢", Spec: "8#", WeightPerUnit: 7.05, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "槽钢", Spec: "10#", WeightPerUnit: 8.595, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "槽钢", Spec: "12#", WeightPerUnit: 10.007, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "槽钢", Spec: "14#", WeightPerUnit: 12.059, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "槽钢", Spec: "16#", WeightPerUnit: 14.491, Unit: "吨", DefaultTaxRate: 0.13},

		// 镀锌管系列
		{Name: "镀锌管", Spec: "1寸", WeightPerUnit: 2.72, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "镀锌管", Spec: "1.2寸", WeightPerUnit: 3.37, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "镀锌管", Spec: "1.5寸", WeightPerUnit: 4.25, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "镀锌管", Spec: "2寸", WeightPerUnit: 5.69, Unit: "吨", DefaultTaxRate: 0.13},
		{Name: "镀锌管", Spec: "2.5寸", WeightPerUnit: 7.54, Unit: "吨", DefaultTaxRate: 0.13},
	}

	return db.Create(&products).Error
}
