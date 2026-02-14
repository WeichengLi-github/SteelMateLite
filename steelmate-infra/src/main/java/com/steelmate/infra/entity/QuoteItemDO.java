package com.steelmate.infra.entity;

import com.baomidou.mybatisplus.annotation.TableId;
import com.baomidou.mybatisplus.annotation.TableName;
import lombok.Data;
import java.math.BigDecimal;

@Data
@TableName("quote_item")
public class QuoteItemDO {
    @TableId
    private Long id;
    private Long quoteId;
    private Long productId;
    private BigDecimal targetWeight;
    private BigDecimal unitPrice;
    private String priceStrategy;
    private BigDecimal marginRate;
    private BigDecimal subtotal;

    public Long getId() { return id; }
    public void setId(Long id) { this.id = id; }
    public Long getQuoteId() { return quoteId; }
    public void setQuoteId(Long quoteId) { this.quoteId = quoteId; }
    public Long getProductId() { return productId; }
    public void setProductId(Long productId) { this.productId = productId; }
    public BigDecimal getTargetWeight() { return targetWeight; }
    public void setTargetWeight(BigDecimal targetWeight) { this.targetWeight = targetWeight; }
    public BigDecimal getUnitPrice() { return unitPrice; }
    public void setUnitPrice(BigDecimal unitPrice) { this.unitPrice = unitPrice; }
    public String getPriceStrategy() { return priceStrategy; }
    public void setPriceStrategy(String priceStrategy) { this.priceStrategy = priceStrategy; }
    public BigDecimal getMarginRate() { return marginRate; }
    public void setMarginRate(BigDecimal marginRate) { this.marginRate = marginRate; }
    public BigDecimal getSubtotal() { return subtotal; }
    public void setSubtotal(BigDecimal subtotal) { this.subtotal = subtotal; }
}
