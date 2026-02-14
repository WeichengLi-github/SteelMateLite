package com.steelmate.domain.model.quote;

import lombok.Data;
import java.math.BigDecimal;
import java.util.List;

/**
 * 报价单明细
 */
@Data
public class QuoteItem {
    private Long id;
    private Long quoteId;
    private Long productId;
    private String productName;
    private String spec;
    private BigDecimal targetWeight; // 想要卖的总吨数
    private BigDecimal unitPrice; // 销售单价
    private String priceStrategy; // 定价策略：MANUAL, MARGIN
    private BigDecimal marginRate; // 利润比
    private BigDecimal subtotal; // 小计

    // 组合来源分配流水
    private List<SourcingAllocation> allocations;

    public void calculateSubtotal() {
        if (targetWeight != null && unitPrice != null) {
            this.subtotal = targetWeight.multiply(unitPrice);
        }
    }

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

    public Long getQuoteId() {
        return quoteId;
    }

    public void setQuoteId(Long quoteId) {
        this.quoteId = quoteId;
    }

    public Long getProductId() {
        return productId;
    }

    public void setProductId(Long productId) {
        this.productId = productId;
    }

    public String getProductName() {
        return productName;
    }

    public void setProductName(String productName) {
        this.productName = productName;
    }

    public String getSpec() {
        return spec;
    }

    public void setSpec(String spec) {
        this.spec = spec;
    }

    public BigDecimal getTargetWeight() {
        return targetWeight;
    }

    public void setTargetWeight(BigDecimal targetWeight) {
        this.targetWeight = targetWeight;
    }

    public BigDecimal getUnitPrice() {
        return unitPrice;
    }

    public void setUnitPrice(BigDecimal unitPrice) {
        this.unitPrice = unitPrice;
    }

    public String getPriceStrategy() {
        return priceStrategy;
    }

    public void setPriceStrategy(String priceStrategy) {
        this.priceStrategy = priceStrategy;
    }

    public BigDecimal getMarginRate() {
        return marginRate;
    }

    public void setMarginRate(BigDecimal marginRate) {
        this.marginRate = marginRate;
    }

    public BigDecimal getSubtotal() {
        return subtotal;
    }

    public void setSubtotal(BigDecimal subtotal) {
        this.subtotal = subtotal;
    }

    public List<SourcingAllocation> getAllocations() {
        return allocations;
    }

    public void setAllocations(List<SourcingAllocation> allocations) {
        this.allocations = allocations;
    }
}
