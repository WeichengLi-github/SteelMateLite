package com.steelmate.infra.entity;

import com.baomidou.mybatisplus.annotation.TableId;
import com.baomidou.mybatisplus.annotation.TableName;
import lombok.Data;
import java.math.BigDecimal;

@Data
@TableName("sourcing_allocation")
public class SourcingAllocationDO {
    @TableId
    private Long id;
    private Long quoteItemId;
    private String sourceType;
    private Long sourceId;
    private BigDecimal allocatedWeight;
    private BigDecimal costPrice;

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
