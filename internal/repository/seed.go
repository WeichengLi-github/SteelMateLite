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
		// === 镀锌管系列 (galvanized_pipe) ===
		// DN15 (4分, 外径21mm) - 含薄壁规格
		{Name: "镀锌管", Spec: "DN15(4分) x 1.4mm", Category: "galvanized_pipe", StandardSize: "DN15", Thickness: 1.4, WeightPerUnit: 0.85, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN15(4分) x 1.6mm", Category: "galvanized_pipe", StandardSize: "DN15", Thickness: 1.6, WeightPerUnit: 0.97, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN15(4分) x 1.8mm", Category: "galvanized_pipe", StandardSize: "DN15", Thickness: 1.8, WeightPerUnit: 1.08, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN15(4分) x 2.0mm", Category: "galvanized_pipe", StandardSize: "DN15", Thickness: 2.0, WeightPerUnit: 1.26, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN15(4分) x 2.25mm", Category: "galvanized_pipe", StandardSize: "DN15", Thickness: 2.25, WeightPerUnit: 1.35, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN15(4分) x 2.5mm", Category: "galvanized_pipe", StandardSize: "DN15", Thickness: 2.5, WeightPerUnit: 1.48, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN15(4分) x 2.75mm", Category: "galvanized_pipe", StandardSize: "DN15", Thickness: 2.75, WeightPerUnit: 1.58, Unit: "吨"},

		// DN20 (6分, 外径27mm) - 含薄壁规格
		{Name: "镀锌管", Spec: "DN20(6分) x 1.4mm", Category: "galvanized_pipe", StandardSize: "DN20", Thickness: 1.4, WeightPerUnit: 1.10, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN20(6分) x 1.6mm", Category: "galvanized_pipe", StandardSize: "DN20", Thickness: 1.6, WeightPerUnit: 1.25, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN20(6分) x 1.8mm", Category: "galvanized_pipe", StandardSize: "DN20", Thickness: 1.8, WeightPerUnit: 1.40, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN20(6分) x 2.0mm", Category: "galvanized_pipe", StandardSize: "DN20", Thickness: 2.0, WeightPerUnit: 1.63, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN20(6分) x 2.25mm", Category: "galvanized_pipe", StandardSize: "DN20", Thickness: 2.25, WeightPerUnit: 1.78, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN20(6分) x 2.5mm", Category: "galvanized_pipe", StandardSize: "DN20", Thickness: 2.5, WeightPerUnit: 1.95, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN20(6分) x 2.75mm", Category: "galvanized_pipe", StandardSize: "DN20", Thickness: 2.75, WeightPerUnit: 2.12, Unit: "吨"},

		// DN25 (1寸, 外径34mm) - 含薄壁规格
		{Name: "镀锌管", Spec: "DN25(1寸) x 1.8mm", Category: "galvanized_pipe", StandardSize: "DN25", Thickness: 1.8, WeightPerUnit: 1.82, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN25(1寸) x 2.0mm", Category: "galvanized_pipe", StandardSize: "DN25", Thickness: 2.0, WeightPerUnit: 2.02, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN25(1寸) x 2.25mm", Category: "galvanized_pipe", StandardSize: "DN25", Thickness: 2.25, WeightPerUnit: 2.45, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN25(1寸) x 2.5mm", Category: "galvanized_pipe", StandardSize: "DN25", Thickness: 2.5, WeightPerUnit: 2.72, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN25(1寸) x 2.75mm", Category: "galvanized_pipe", StandardSize: "DN25", Thickness: 2.75, WeightPerUnit: 2.98, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN25(1寸) x 3.0mm", Category: "galvanized_pipe", StandardSize: "DN25", Thickness: 3.0, WeightPerUnit: 3.25, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN25(1寸) x 3.25mm", Category: "galvanized_pipe", StandardSize: "DN25", Thickness: 3.25, WeightPerUnit: 3.48, Unit: "吨"},

		// DN32 (1.25寸/1.2寸, 外径42mm) - 含薄壁规格
		{Name: "镀锌管", Spec: "DN32(1.2寸) x 1.8mm", Category: "galvanized_pipe", StandardSize: "DN32", Thickness: 1.8, WeightPerUnit: 2.32, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN32(1.2寸) x 2.0mm", Category: "galvanized_pipe", StandardSize: "DN32", Thickness: 2.0, WeightPerUnit: 2.58, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN32(1.2寸) x 2.5mm", Category: "galvanized_pipe", StandardSize: "DN32", Thickness: 2.5, WeightPerUnit: 3.45, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN32(1.2寸) x 2.75mm", Category: "galvanized_pipe", StandardSize: "DN32", Thickness: 2.75, WeightPerUnit: 3.78, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN32(1.2寸) x 3.0mm", Category: "galvanized_pipe", StandardSize: "DN32", Thickness: 3.0, WeightPerUnit: 4.12, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN32(1.2寸) x 3.25mm", Category: "galvanized_pipe", StandardSize: "DN32", Thickness: 3.25, WeightPerUnit: 4.45, Unit: "吨"},

		// DN40 (1.5寸, 外径48mm) - 含薄壁规格
		{Name: "镀锌管", Spec: "DN40(1.5寸) x 2.0mm", Category: "galvanized_pipe", StandardSize: "DN40", Thickness: 2.0, WeightPerUnit: 3.10, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN40(1.5寸) x 2.5mm", Category: "galvanized_pipe", StandardSize: "DN40", Thickness: 2.5, WeightPerUnit: 4.05, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN40(1.5寸) x 2.75mm", Category: "galvanized_pipe", StandardSize: "DN40", Thickness: 2.75, WeightPerUnit: 4.45, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN40(1.5寸) x 3.0mm", Category: "galvanized_pipe", StandardSize: "DN40", Thickness: 3.0, WeightPerUnit: 4.88, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN40(1.5寸) x 3.25mm", Category: "galvanized_pipe", StandardSize: "DN40", Thickness: 3.25, WeightPerUnit: 5.25, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN40(1.5寸) x 3.5mm", Category: "galvanized_pipe", StandardSize: "DN40", Thickness: 3.5, WeightPerUnit: 5.68, Unit: "吨"},

		// DN50 (2寸, 外径60mm) - 含薄壁规格
		{Name: "镀锌管", Spec: "DN50(2寸) x 2.0mm", Category: "galvanized_pipe", StandardSize: "DN50", Thickness: 2.0, WeightPerUnit: 3.92, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN50(2寸) x 2.5mm", Category: "galvanized_pipe", StandardSize: "DN50", Thickness: 2.5, WeightPerUnit: 4.85, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN50(2寸) x 2.75mm", Category: "galvanized_pipe", StandardSize: "DN50", Thickness: 2.75, WeightPerUnit: 5.85, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN50(2寸) x 3.0mm", Category: "galvanized_pipe", StandardSize: "DN50", Thickness: 3.0, WeightPerUnit: 6.35, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN50(2寸) x 3.25mm", Category: "galvanized_pipe", StandardSize: "DN50", Thickness: 3.25, WeightPerUnit: 6.85, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN50(2寸) x 3.5mm", Category: "galvanized_pipe", StandardSize: "DN50", Thickness: 3.5, WeightPerUnit: 7.35, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN50(2寸) x 3.75mm", Category: "galvanized_pipe", StandardSize: "DN50", Thickness: 3.75, WeightPerUnit: 7.88, Unit: "吨"},

		// DN65 (2.5寸, 外径76mm)
		{Name: "镀锌管", Spec: "DN65(2.5寸) x 3.0mm", Category: "galvanized_pipe", StandardSize: "DN65", Thickness: 3.0, WeightPerUnit: 8.25, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN65(2.5寸) x 3.25mm", Category: "galvanized_pipe", StandardSize: "DN65", Thickness: 3.25, WeightPerUnit: 8.85, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN65(2.5寸) x 3.5mm", Category: "galvanized_pipe", StandardSize: "DN65", Thickness: 3.5, WeightPerUnit: 9.45, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN65(2.5寸) x 3.75mm", Category: "galvanized_pipe", StandardSize: "DN65", Thickness: 3.75, WeightPerUnit: 10.15, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN65(2.5寸) x 4.0mm", Category: "galvanized_pipe", StandardSize: "DN65", Thickness: 4.0, WeightPerUnit: 10.85, Unit: "吨"},

		// DN80 (3寸, 外径89mm)
		{Name: "镀锌管", Spec: "DN80(3寸) x 3.0mm", Category: "galvanized_pipe", StandardSize: "DN80", Thickness: 3.0, WeightPerUnit: 10.55, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN80(3寸) x 3.25mm", Category: "galvanized_pipe", StandardSize: "DN80", Thickness: 3.25, WeightPerUnit: 11.35, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN80(3寸) x 3.5mm", Category: "galvanized_pipe", StandardSize: "DN80", Thickness: 3.5, WeightPerUnit: 12.15, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN80(3寸) x 3.75mm", Category: "galvanized_pipe", StandardSize: "DN80", Thickness: 3.75, WeightPerUnit: 12.95, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN80(3寸) x 4.0mm", Category: "galvanized_pipe", StandardSize: "DN80", Thickness: 4.0, WeightPerUnit: 13.75, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN80(3寸) x 4.25mm", Category: "galvanized_pipe", StandardSize: "DN80", Thickness: 4.25, WeightPerUnit: 14.55, Unit: "吨"},

		// DN100 (4寸, 外径114mm)
		{Name: "镀锌管", Spec: "DN100(4寸) x 3.25mm", Category: "galvanized_pipe", StandardSize: "DN100", Thickness: 3.25, WeightPerUnit: 14.85, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN100(4寸) x 3.5mm", Category: "galvanized_pipe", StandardSize: "DN100", Thickness: 3.5, WeightPerUnit: 15.85, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN100(4寸) x 3.75mm", Category: "galvanized_pipe", StandardSize: "DN100", Thickness: 3.75, WeightPerUnit: 16.95, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN100(4寸) x 4.0mm", Category: "galvanized_pipe", StandardSize: "DN100", Thickness: 4.0, WeightPerUnit: 18.05, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN100(4寸) x 4.25mm", Category: "galvanized_pipe", StandardSize: "DN100", Thickness: 4.25, WeightPerUnit: 19.15, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN100(4寸) x 4.5mm", Category: "galvanized_pipe", StandardSize: "DN100", Thickness: 4.5, WeightPerUnit: 20.25, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN100(4寸) x 4.75mm", Category: "galvanized_pipe", StandardSize: "DN100", Thickness: 4.75, WeightPerUnit: 21.35, Unit: "吨"},

		// DN125 (5寸, 外径140mm)
		{Name: "镀锌管", Spec: "DN125(5寸) x 4.0mm", Category: "galvanized_pipe", StandardSize: "DN125", Thickness: 4.0, WeightPerUnit: 22.0, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN125(5寸) x 4.5mm", Category: "galvanized_pipe", StandardSize: "DN125", Thickness: 4.5, WeightPerUnit: 24.5, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN125(5寸) x 5.0mm", Category: "galvanized_pipe", StandardSize: "DN125", Thickness: 5.0, WeightPerUnit: 27.0, Unit: "吨"},

		// DN150 (6寸, 外径165mm)
		{Name: "镀锌管", Spec: "DN150(6寸) x 4.0mm", Category: "galvanized_pipe", StandardSize: "DN150", Thickness: 4.0, WeightPerUnit: 26.0, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN150(6寸) x 4.5mm", Category: "galvanized_pipe", StandardSize: "DN150", Thickness: 4.5, WeightPerUnit: 29.0, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN150(6寸) x 5.0mm", Category: "galvanized_pipe", StandardSize: "DN150", Thickness: 5.0, WeightPerUnit: 32.0, Unit: "吨"},

		// DN200 (8寸, 外径219mm)
		{Name: "镀锌管", Spec: "DN200(8寸) x 5.0mm", Category: "galvanized_pipe", StandardSize: "DN200", Thickness: 5.0, WeightPerUnit: 42.5, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN200(8寸) x 6.0mm", Category: "galvanized_pipe", StandardSize: "DN200", Thickness: 6.0, WeightPerUnit: 50.5, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN200(8寸) x 7.0mm", Category: "galvanized_pipe", StandardSize: "DN200", Thickness: 7.0, WeightPerUnit: 58.5, Unit: "吨"},

		// DN250 (10寸, 外径273mm)
		{Name: "镀锌管", Spec: "DN250(10寸) x 6.0mm", Category: "galvanized_pipe", StandardSize: "DN250", Thickness: 6.0, WeightPerUnit: 64.0, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN250(10寸) x 7.0mm", Category: "galvanized_pipe", StandardSize: "DN250", Thickness: 7.0, WeightPerUnit: 74.0, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN250(10寸) x 8.0mm", Category: "galvanized_pipe", StandardSize: "DN250", Thickness: 8.0, WeightPerUnit: 84.0, Unit: "吨"},

		// DN300 (12寸, 外径325mm)
		{Name: "镀锌管", Spec: "DN300(12寸) x 7.0mm", Category: "galvanized_pipe", StandardSize: "DN300", Thickness: 7.0, WeightPerUnit: 89.0, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN300(12寸) x 8.0mm", Category: "galvanized_pipe", StandardSize: "DN300", Thickness: 8.0, WeightPerUnit: 101.0, Unit: "吨"},
		{Name: "镀锌管", Spec: "DN300(12寸) x 9.0mm", Category: "galvanized_pipe", StandardSize: "DN300", Thickness: 9.0, WeightPerUnit: 113.0, Unit: "吨"},

		// === 螺纹钢系列 (rebar) ===
		{Name: "螺纹钢", Spec: "Φ6", Category: "rebar", StandardSize: "Φ6", WeightPerUnit: 0.222, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ8", Category: "rebar", StandardSize: "Φ8", WeightPerUnit: 0.395, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ10", Category: "rebar", StandardSize: "Φ10", WeightPerUnit: 0.617, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ12", Category: "rebar", StandardSize: "Φ12", WeightPerUnit: 0.888, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ14", Category: "rebar", StandardSize: "Φ14", WeightPerUnit: 1.21, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ16", Category: "rebar", StandardSize: "Φ16", WeightPerUnit: 1.58, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ18", Category: "rebar", StandardSize: "Φ18", WeightPerUnit: 2.0, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ20", Category: "rebar", StandardSize: "Φ20", WeightPerUnit: 2.47, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ22", Category: "rebar", StandardSize: "Φ22", WeightPerUnit: 2.98, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ25", Category: "rebar", StandardSize: "Φ25", WeightPerUnit: 3.85, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ28", Category: "rebar", StandardSize: "Φ28", WeightPerUnit: 4.83, Unit: "吨"},
		{Name: "螺纹钢", Spec: "Φ32", Category: "rebar", StandardSize: "Φ32", WeightPerUnit: 6.31, Unit: "吨"},

		// === 槽钢 (channel_steel) ===
		{Name: "槽钢", Spec: "5#(50mm)", Category: "channel_steel", StandardSize: "5#", WeightPerUnit: 5.438, Unit: "吨"},
		{Name: "槽钢", Spec: "6.3#(63mm)", Category: "channel_steel", StandardSize: "6.3#", WeightPerUnit: 6.634, Unit: "吨"},
		{Name: "槽钢", Spec: "8#(80mm)", Category: "channel_steel", StandardSize: "8#", WeightPerUnit: 8.045, Unit: "吨"},
		{Name: "槽钢", Spec: "10#(100mm)", Category: "channel_steel", StandardSize: "10#", WeightPerUnit: 10.007, Unit: "吨"},
		{Name: "槽钢", Spec: "12#(120mm)", Category: "channel_steel", StandardSize: "12#", WeightPerUnit: 12.059, Unit: "吨"},
		{Name: "槽钢", Spec: "14a#(140mm)", Category: "channel_steel", StandardSize: "14#", WeightPerUnit: 14.535, Unit: "吨"},
		{Name: "槽钢", Spec: "14b#(140mm)", Category: "channel_steel", StandardSize: "14#", WeightPerUnit: 16.733, Unit: "吨"},
		{Name: "槽钢", Spec: "16a#(160mm)", Category: "channel_steel", StandardSize: "16#", WeightPerUnit: 17.24, Unit: "吨"},
		{Name: "槽钢", Spec: "16b#(160mm)", Category: "channel_steel", StandardSize: "16#", WeightPerUnit: 19.752, Unit: "吨"},
		{Name: "槽钢", Spec: "18a#(180mm)", Category: "channel_steel", StandardSize: "18#", WeightPerUnit: 20.174, Unit: "吨"},
		{Name: "槽钢", Spec: "18b#(180mm)", Category: "channel_steel", StandardSize: "18#", WeightPerUnit: 23.0, Unit: "吨"},
		{Name: "槽钢", Spec: "20a#(200mm)", Category: "channel_steel", StandardSize: "20#", WeightPerUnit: 22.637, Unit: "吨"},
		{Name: "槽钢", Spec: "20b#(200mm)", Category: "channel_steel", StandardSize: "20#", WeightPerUnit: 25.777, Unit: "吨"},
		{Name: "槽钢", Spec: "22a#(220mm)", Category: "channel_steel", StandardSize: "22#", WeightPerUnit: 24.999, Unit: "吨"},
		{Name: "槽钢", Spec: "22b#(220mm)", Category: "channel_steel", StandardSize: "22#", WeightPerUnit: 28.453, Unit: "吨"},
		{Name: "槽钢", Spec: "25a#(250mm)", Category: "channel_steel", StandardSize: "25#", WeightPerUnit: 28.21, Unit: "吨"},
		{Name: "槽钢", Spec: "25b#(250mm)", Category: "channel_steel", StandardSize: "25#", WeightPerUnit: 32.978, Unit: "吨"},
		{Name: "槽钢", Spec: "28a#(280mm)", Category: "channel_steel", StandardSize: "28#", WeightPerUnit: 32.499, Unit: "吨"},
		{Name: "槽钢", Spec: "28b#(280mm)", Category: "channel_steel", StandardSize: "28#", WeightPerUnit: 37.581, Unit: "吨"},
		{Name: "槽钢", Spec: "30a#(300mm)", Category: "channel_steel", StandardSize: "30#", WeightPerUnit: 35.07, Unit: "吨"},
		{Name: "槽钢", Spec: "30b#(300mm)", Category: "channel_steel", StandardSize: "30#", WeightPerUnit: 40.466, Unit: "吨"},
		{Name: "槽钢", Spec: "32a#(320mm)", Category: "channel_steel", StandardSize: "32#", WeightPerUnit: 38.348, Unit: "吨"},
		{Name: "槽钢", Spec: "32b#(320mm)", Category: "channel_steel", StandardSize: "32#", WeightPerUnit: 44.058, Unit: "吨"},
		{Name: "槽钢", Spec: "36a#(360mm)", Category: "channel_steel", StandardSize: "36#", WeightPerUnit: 44.588, Unit: "吨"},
		{Name: "槽钢", Spec: "36b#(360mm)", Category: "channel_steel", StandardSize: "36#", WeightPerUnit: 50.926, Unit: "吨"},
		{Name: "槽钢", Spec: "40a#(400mm)", Category: "channel_steel", StandardSize: "40#", WeightPerUnit: 51.172, Unit: "吨"},
		{Name: "槽钢", Spec: "40b#(400mm)", Category: "channel_steel", StandardSize: "40#", WeightPerUnit: 58.138, Unit: "吨"},

		// === 工字钢 (i_steel) ===
		{Name: "工字钢", Spec: "10#(100mm)", Category: "i_steel", StandardSize: "10#", WeightPerUnit: 11.261, Unit: "吨"},
		{Name: "工字钢", Spec: "12#(120mm)", Category: "i_steel", StandardSize: "12#", WeightPerUnit: 14.223, Unit: "吨"},
		{Name: "工字钢", Spec: "14#(140mm)", Category: "i_steel", StandardSize: "14#", WeightPerUnit: 16.89, Unit: "吨"},
		{Name: "工字钢", Spec: "16#(160mm)", Category: "i_steel", StandardSize: "16#", WeightPerUnit: 20.513, Unit: "吨"},
		{Name: "工字钢", Spec: "18#(180mm)", Category: "i_steel", StandardSize: "18#", WeightPerUnit: 24.143, Unit: "吨"},
		{Name: "工字钢", Spec: "20a#(200mm)", Category: "i_steel", StandardSize: "20#", WeightPerUnit: 27.929, Unit: "吨"},
		{Name: "工字钢", Spec: "20b#(200mm)", Category: "i_steel", StandardSize: "20#", WeightPerUnit: 31.069, Unit: "吨"},
		{Name: "工字钢", Spec: "22a#(220mm)", Category: "i_steel", StandardSize: "22#", WeightPerUnit: 33.07, Unit: "吨"},
		{Name: "工字钢", Spec: "22b#(220mm)", Category: "i_steel", StandardSize: "22#", WeightPerUnit: 36.524, Unit: "吨"},
		{Name: "工字钢", Spec: "25a#(250mm)", Category: "i_steel", StandardSize: "25#", WeightPerUnit: 38.105, Unit: "吨"},
		{Name: "工字钢", Spec: "25b#(250mm)", Category: "i_steel", StandardSize: "25#", WeightPerUnit: 42.03, Unit: "吨"},
		{Name: "工字钢", Spec: "28a#(280mm)", Category: "i_steel", StandardSize: "28#", WeightPerUnit: 43.492, Unit: "吨"},
		{Name: "工字钢", Spec: "28b#(280mm)", Category: "i_steel", StandardSize: "28#", WeightPerUnit: 47.888, Unit: "吨"},
		{Name: "工字钢", Spec: "30a#(300mm)", Category: "i_steel", StandardSize: "30#", WeightPerUnit: 46.552, Unit: "吨"},
		{Name: "工字钢", Spec: "30b#(300mm)", Category: "i_steel", StandardSize: "30#", WeightPerUnit: 51.419, Unit: "吨"},
		{Name: "工字钢", Spec: "32a#(320mm)", Category: "i_steel", StandardSize: "32#", WeightPerUnit: 50.614, Unit: "吨"},
		{Name: "工字钢", Spec: "32b#(320mm)", Category: "i_steel", StandardSize: "32#", WeightPerUnit: 55.795, Unit: "吨"},
		{Name: "工字钢", Spec: "32c#(320mm)", Category: "i_steel", StandardSize: "32#", WeightPerUnit: 60.976, Unit: "吨"},
		{Name: "工字钢", Spec: "36a#(360mm)", Category: "i_steel", StandardSize: "36#", WeightPerUnit: 60.037, Unit: "吨"},
		{Name: "工字钢", Spec: "36b#(360mm)", Category: "i_steel", StandardSize: "36#", WeightPerUnit: 66.161, Unit: "吨"},
		{Name: "工字钢", Spec: "36c#(360mm)", Category: "i_steel", StandardSize: "36#", WeightPerUnit: 72.285, Unit: "吨"},
		{Name: "工字钢", Spec: "40a#(400mm)", Category: "i_steel", StandardSize: "40#", WeightPerUnit: 67.598, Unit: "吨"},
		{Name: "工字钢", Spec: "40b#(400mm)", Category: "i_steel", StandardSize: "40#", WeightPerUnit: 73.878, Unit: "吨"},
		{Name: "工字钢", Spec: "40c#(400mm)", Category: "i_steel", StandardSize: "40#", WeightPerUnit: 80.158, Unit: "吨"},

		// === 角钢 (angle_steel) ===
		{Name: "角钢", Spec: "3#(30x30x3)", Category: "angle_steel", StandardSize: "30x30", WeightPerUnit: 1.373, Unit: "吨"},
		{Name: "角钢", Spec: "3#(30x30x4)", Category: "angle_steel", StandardSize: "30x30", WeightPerUnit: 1.786, Unit: "吨"},
		{Name: "角钢", Spec: "4#(40x40x3)", Category: "angle_steel", StandardSize: "40x40", WeightPerUnit: 1.852, Unit: "吨"},
		{Name: "角钢", Spec: "4#(40x40x4)", Category: "angle_steel", StandardSize: "40x40", WeightPerUnit: 2.422, Unit: "吨"},
		{Name: "角钢", Spec: "4#(40x40x5)", Category: "angle_steel", StandardSize: "40x40", WeightPerUnit: 2.976, Unit: "吨"},
		{Name: "角钢", Spec: "5#(50x50x3)", Category: "angle_steel", StandardSize: "50x50", WeightPerUnit: 2.332, Unit: "吨"},
		{Name: "角钢", Spec: "5#(50x50x4)", Category: "angle_steel", StandardSize: "50x50", WeightPerUnit: 3.059, Unit: "吨"},
		{Name: "角钢", Spec: "5#(50x50x5)", Category: "angle_steel", StandardSize: "50x50", WeightPerUnit: 3.77, Unit: "吨"},
		{Name: "角钢", Spec: "5#(50x50x6)", Category: "angle_steel", StandardSize: "50x50", WeightPerUnit: 4.465, Unit: "吨"},
		{Name: "角钢", Spec: "6.3#(63x63x4)", Category: "angle_steel", StandardSize: "63x63", WeightPerUnit: 3.907, Unit: "吨"},
		{Name: "角钢", Spec: "6.3#(63x63x5)", Category: "angle_steel", StandardSize: "63x63", WeightPerUnit: 4.823, Unit: "吨"},
		{Name: "角钢", Spec: "6.3#(63x63x6)", Category: "angle_steel", StandardSize: "63x63", WeightPerUnit: 5.723, Unit: "吨"},
		{Name: "角钢", Spec: "7#(70x70x5)", Category: "angle_steel", StandardSize: "70x70", WeightPerUnit: 5.397, Unit: "吨"},
		{Name: "角钢", Spec: "7#(70x70x6)", Category: "angle_steel", StandardSize: "70x70", WeightPerUnit: 6.413, Unit: "吨"},
		{Name: "角钢", Spec: "7#(70x70x7)", Category: "angle_steel", StandardSize: "70x70", WeightPerUnit: 7.398, Unit: "吨"},
		{Name: "角钢", Spec: "8#(80x80x6)", Category: "angle_steel", StandardSize: "80x80", WeightPerUnit: 7.393, Unit: "吨"},
		{Name: "角钢", Spec: "8#(80x80x7)", Category: "angle_steel", StandardSize: "80x80", WeightPerUnit: 8.534, Unit: "吨"},
		{Name: "角钢", Spec: "8#(80x80x8)", Category: "angle_steel", StandardSize: "80x80", WeightPerUnit: 9.658, Unit: "吨"},
		{Name: "角钢", Spec: "10#(100x100x6)", Category: "angle_steel", StandardSize: "100x100", WeightPerUnit: 9.366, Unit: "吨"},
		{Name: "角钢", Spec: "10#(100x100x7)", Category: "angle_steel", StandardSize: "100x100", WeightPerUnit: 10.824, Unit: "吨"},
		{Name: "角钢", Spec: "10#(100x100x8)", Category: "angle_steel", StandardSize: "100x100", WeightPerUnit: 12.265, Unit: "吨"},
		{Name: "角钢", Spec: "10#(100x100x10)", Category: "angle_steel", StandardSize: "100x100", WeightPerUnit: 15.094, Unit: "吨"},
	}

	return db.Create(&products).Error
}
