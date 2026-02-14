package com.steelmate.application.service;

import com.steelmate.domain.model.product.ProductStandard;
import java.util.List;

/**
 * 产品标准库业务接口
 */
public interface ProductStandardService {
    List<ProductStandard> listAll();
    
    ProductStandard getById(Long id);
    
    void save(ProductStandard productStandard);
    
    void delete(Long id);
    
    List<ProductStandard> searchByName(String name);
}
