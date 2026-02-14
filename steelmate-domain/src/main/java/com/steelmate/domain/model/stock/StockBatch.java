package com.steelmate.domain.model.stock;

import com.steelmate.common.exception.BusinessException;
import lombok.Data;
import java.math.BigDecimal;

/**
 * 库存批次：方案 A 的核心实体
 */
@Data
public class StockBatch {
    private Long id;
    private Long productId;
    private String batchNo;
    
    private BigDecimal purchasePrice; // 进价
    private Boolean isTaxIncluded;    // 是否含税
    
    private BigDecimal initialWeight; // 初始重量
    private BigDecimal currentWeight; // 当前物理剩余重量
    private BigDecimal lockedWeight;  // 已锁定重量 (答应卖了还没拉走的)
    
    private String locationNote;      // 位置备注
    private String latestImagePath;   // 视觉锚点：最新照片路径

    /**
     * 计算当前真正可售的重量
     */
    public BigDecimal getAvailableWeight() {
        return currentWeight.subtract(lockedWeight);
    }

    /**
     * 锁定库存操作
     * @param weight 想要锁定的重量
     */
    public void lock(BigDecimal weight) {
        if (weight.compareTo(BigDecimal.ZERO) <= 0) {
            throw new BusinessException("锁定重量必须大于0");
        }
        
        if (getAvailableWeight().compareTo(weight) < 0) {
            throw new BusinessException("库存不足，无法锁定。可用：" + getAvailableWeight() + "，请求：" + weight);
        }
        
        this.lockedWeight = this.lockedWeight.add(weight);
    }

    /**
     * 解锁库存（如客户反悔）
     */
    public void unlock(BigDecimal weight) {
        if (weight.compareTo(lockedWeight) > 0) {
            this.lockedWeight = BigDecimal.ZERO;
        } else {
            this.lockedWeight = this.lockedWeight.subtract(weight);
        }
    }

    /**
     * 实际发货核销
     * 逻辑：物理库存和锁定库存同时扣减
     */
    public void ship(BigDecimal weight) {
        if (weight.compareTo(currentWeight) > 0) {
            throw new BusinessException("发货重量不能大于物理库存");
        }
        this.currentWeight = this.currentWeight.subtract(weight);
        // 发货时同步减少锁定额度
        this.unlock(weight);
    }
}
