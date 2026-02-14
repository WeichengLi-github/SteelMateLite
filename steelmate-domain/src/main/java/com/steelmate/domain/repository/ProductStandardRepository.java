package com.steelmate.domain.repository;

import com.steelmate.domain.model.product.ProductStandard;
import java.util.List;
import java.util.Optional;

/**
 * 产品标准库存储接口
 */
public interface ProductStandardRepository {
    Optional<ProductStandard> findById(Long id);
    
    List<ProductStandard> findAll();
    
    void save(ProductStandard productStandard);
    
    void deleteById(Long id);
    
    List<ProductStandard> findByNameLike(String name);
}
