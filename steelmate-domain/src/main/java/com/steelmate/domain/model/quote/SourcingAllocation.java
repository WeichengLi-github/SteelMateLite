package com.steelmate.domain.model.quote;

import lombok.Data;
import java.math.BigDecimal;

/**
 * 货源分配：自有库存、同行调货、工厂直发
 */
@Data
public class SourcingAllocation {
    private Long id;
    private Long quoteItemId;
    private String sourceType; // STOCK, PEER, DIRECT
    private Long sourceId;     // 关联 stock_batch.id 或 peer.id
    private BigDecimal allocatedWeight; // 分摊重量
    private BigDecimal costPrice;       // 当时的进价/成本价

    public Long getId() { return id; }
    public void setId(Long id) { this.id = id; }
    public Long getQuoteItemId() { return quoteItemId; }
    public void setQuoteItemId(Long quoteItemId) { this.quoteItemId = quoteItemId; }
    public String getSourceType() { return sourceType; }
    public void setSourceType(String sourceType) { this.sourceType = sourceType; }
    public Long getSourceId() { return sourceId; }
    public void setSourceId(Long sourceId) { this.sourceId = sourceId; }
    public BigDecimal getAllocatedWeight() { return allocatedWeight; }
    public void setAllocatedWeight(BigDecimal allocatedWeight) { this.allocatedWeight = allocatedWeight; }
    public BigDecimal getCostPrice() { return costPrice; }
    public void setCostPrice(BigDecimal costPrice) { this.costPrice = costPrice; }
}
