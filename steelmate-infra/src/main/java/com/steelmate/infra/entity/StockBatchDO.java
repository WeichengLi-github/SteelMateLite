package com.steelmate.infra.entity;

import com.baomidou.mybatisplus.annotation.TableId;
import com.baomidou.mybatisplus.annotation.TableName;
import lombok.Data;
import java.math.BigDecimal;
import java.time.LocalDateTime;

@TableName("stock_batch")
public class StockBatchDO {
    @TableId
    private Long id;
    private Long productId;
    private String batchNo;
    private BigDecimal purchasePrice;
    private Boolean isTaxIncluded;
    private BigDecimal initialWeight;
    private BigDecimal currentWeight;
    private BigDecimal lockedWeight;
    private String locationNote;
    private String latestImagePath;
    private LocalDateTime purchasedAt;
    private LocalDateTime createdAt;

    public Long getId() { return id; }
    public void setId(Long id) { this.id = id; }
    public Long getProductId() { return productId; }
    public void setProductId(Long productId) { this.productId = productId; }
    public String getBatchNo() { return batchNo; }
    public void setBatchNo(String batchNo) { this.batchNo = batchNo; }
    public BigDecimal getPurchasePrice() { return purchasePrice; }
    public void setPurchasePrice(BigDecimal purchasePrice) { this.purchasePrice = purchasePrice; }
    public Boolean getIsTaxIncluded() { return isTaxIncluded; }
    public void setIsTaxIncluded(Boolean isTaxIncluded) { this.isTaxIncluded = isTaxIncluded; }
    public BigDecimal getInitialWeight() { return initialWeight; }
    public void setInitialWeight(BigDecimal initialWeight) { this.initialWeight = initialWeight; }
    public BigDecimal getCurrentWeight() { return currentWeight; }
    public void setCurrentWeight(BigDecimal currentWeight) { this.currentWeight = currentWeight; }
    public BigDecimal getLockedWeight() { return lockedWeight; }
    public void setLockedWeight(BigDecimal lockedWeight) { this.lockedWeight = lockedWeight; }
    public String getLocationNote() { return locationNote; }
    public void setLocationNote(String locationNote) { this.locationNote = locationNote; }
    public String getLatestImagePath() { return latestImagePath; }
    public void setLatestImagePath(String latestImagePath) { this.latestImagePath = latestImagePath; }
    public LocalDateTime getPurchasedAt() { return purchasedAt; }
    public void setPurchasedAt(LocalDateTime purchasedAt) { this.purchasedAt = purchasedAt; }
    public LocalDateTime getCreatedAt() { return createdAt; }
    public void setCreatedAt(LocalDateTime createdAt) { this.createdAt = createdAt; }
}
