package com.steelmate.application.service.impl;

import com.steelmate.application.dto.StockInRequest;
import com.steelmate.application.service.StockInService;
import com.steelmate.common.exception.BusinessException;
import com.steelmate.domain.model.product.ProductStandard;
import com.steelmate.domain.model.stock.StockBatch;
import com.steelmate.domain.repository.ProductStandardRepository;
import com.steelmate.domain.repository.StockBatchRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;

@Service
@RequiredArgsConstructor
public class StockInServiceImpl implements StockInService {

    private final ProductStandardRepository productRepository;
    private final StockBatchRepository stockRepository;

    @Override
    @Transactional
    public StockBatch executeStockIn(StockInRequest request) {
        // 1. 获取产品档案以辅助计算重量
        ProductStandard product = productRepository.findById(request.getProductStandardId())
                .orElseThrow(() -> new BusinessException("产品规格不存在"));

        // 2. 重量逻辑：若实重为空，自动填入理重
        BigDecimal finalWeight = request.getActualWeight();
        if (finalWeight == null) {
            finalWeight = product.calculateWeight(request.getQuantityPcs());
        }

        // 3. 创建批次实体
        StockBatch batch = new StockBatch();
        batch.setProductId(product.getId());
        batch.setBatchNo("BATCH-" + System.currentTimeMillis());
        batch.setInitialWeight(finalWeight);
        batch.setCurrentWeight(finalWeight);
        batch.setLockedWeight(BigDecimal.ZERO);

        // 4. 处理价格三要素 (裸价换算为含税价作为持久化参考)
        BigDecimal taxRate = request.getTaxRate() != null ? request.getTaxRate() : new BigDecimal("0.13");
        batch.setPurchasePrice(request.getBarePrice().multiply(BigDecimal.ONE.add(taxRate)));
        batch.setIsTaxIncluded(true);

        batch.setLocationNote(request.getLocationNote());
        batch.setLatestImagePath(request.getImageTempPath());

        // 5. 保存
        stockRepository.save(batch);

        return batch;
    }

    @Override
    public java.util.List<StockBatch> getBatches(Long productId) {
        if (productId != null) {
            return stockRepository.findByProductId(productId);
        }
        return stockRepository.findAll();
    }

    @Override
    @Transactional
    public void updateBatch(StockBatch batch) {
        stockRepository.save(batch);
    }
}
