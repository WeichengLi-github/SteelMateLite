package com.steelmate.application.service.impl;

import com.steelmate.application.service.ProductStandardService;
import com.steelmate.domain.model.product.ProductStandard;
import com.steelmate.domain.repository.ProductStandardRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;

@Service
@RequiredArgsConstructor
public class ProductStandardServiceImpl implements ProductStandardService {

    private final ProductStandardRepository repository;

    @Override
    public List<ProductStandard> listAll() {
        return repository.findAll();
    }

    @Override
    public ProductStandard getById(Long id) {
        return repository.findById(id).orElse(null);
    }

    @Override
    @Transactional
    public void save(ProductStandard productStandard) {
        repository.save(productStandard);
    }

    @Override
    @Transactional
    public void delete(Long id) {
        repository.deleteById(id);
    }

    @Override
    public List<ProductStandard> searchByName(String name) {
        return repository.findByNameLike(name);
    }
}
