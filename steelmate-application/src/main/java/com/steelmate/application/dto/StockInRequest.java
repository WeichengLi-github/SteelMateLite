package com.steelmate.application.dto;

import lombok.Data;
import java.math.BigDecimal;

public class StockInRequest {
    private Long productStandardId;
    private Integer quantityPcs;      // 支数
    private BigDecimal actualWeight;   // 实重
    private BigDecimal barePrice;      // 裸价
    private BigDecimal taxRate;       // 税率
    private String locationNote;      // 位置备注
    private String imageTempPath;     // 临时图片路径

    public Long getProductStandardId() { return productStandardId; }
    public void setProductStandardId(Long productStandardId) { this.productStandardId = productStandardId; }
    public Integer getQuantityPcs() { return quantityPcs; }
    public void setQuantityPcs(Integer quantityPcs) { this.quantityPcs = quantityPcs; }
    public BigDecimal getActualWeight() { return actualWeight; }
    public void setActualWeight(BigDecimal actualWeight) { this.actualWeight = actualWeight; }
    public BigDecimal getBarePrice() { return barePrice; }
    public void setBarePrice(BigDecimal barePrice) { this.barePrice = barePrice; }
    public BigDecimal getTaxRate() { return taxRate; }
    public void setTaxRate(BigDecimal taxRate) { this.taxRate = taxRate; }
    public String getLocationNote() { return locationNote; }
    public void setLocationNote(String locationNote) { this.locationNote = locationNote; }
    public String getImageTempPath() { return imageTempPath; }
    public void setImageTempPath(String imageTempPath) { this.imageTempPath = imageTempPath; }
}
