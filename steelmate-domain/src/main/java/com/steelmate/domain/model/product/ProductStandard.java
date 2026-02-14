package com.steelmate.domain.model.product;

import lombok.Data;
import java.math.BigDecimal;
import java.math.RoundingMode;

/**
 * 产品标准库：定义钢材的物理属性和理重换算逻辑
 */
@Data
public class ProductStandard {
    private Long id;
    private String name;      // 品名：如 螺纹钢
    private String spec;      // 规格：如 φ20
    private String material;  // 材质：如 HRB400
    private String aliases;   // 别名集合 (JSON)
    
    /**
     * 理重系数：每米或每支的重量 (kg)
     */
    private BigDecimal theoreticalWeight;

    /**
     * 根据支数计算理论重量（吨）
     * 逻辑：(支数 * 单支理重) / 1000
     */
    public BigDecimal calculateWeight(int quantity) {
        if (theoreticalWeight == null) return BigDecimal.ZERO;
        
        return theoreticalWeight.multiply(BigDecimal.valueOf(quantity))
                .divide(BigDecimal.valueOf(1000), 3, RoundingMode.HALF_UP);
    }
}
