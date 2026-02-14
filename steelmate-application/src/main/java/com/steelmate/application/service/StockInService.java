package com.steelmate.application.service;

import com.steelmate.application.dto.StockInRequest;
import com.steelmate.domain.model.stock.StockBatch;

public interface StockInService {
    /**
     * 执行入库
     */
    StockBatch executeStockIn(StockInRequest request);

    java.util.List<StockBatch> getBatches(Long productId);

    void updateBatch(StockBatch batch);
}
