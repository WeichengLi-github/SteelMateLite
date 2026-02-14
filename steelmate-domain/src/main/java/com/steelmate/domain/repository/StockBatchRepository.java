package com.steelmate.domain.repository;

import com.steelmate.domain.model.stock.StockBatch;
import java.util.List;
import java.util.Optional;

public interface StockBatchRepository {
    Optional<StockBatch> findById(Long id);

    void save(StockBatch batch);

    List<StockBatch> findByProductId(Long productId);

    List<StockBatch> findAll();
}
