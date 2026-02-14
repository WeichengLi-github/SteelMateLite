package com.steelmate.infra.repository.impl;

import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import com.steelmate.domain.model.product.ProductStandard;
import com.steelmate.domain.repository.ProductStandardRepository;
import com.steelmate.infra.entity.ProductStandardDO;
import com.steelmate.infra.mapper.ProductStandardMapper;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.BeanUtils;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;
import java.util.stream.Collectors;

@Repository
@RequiredArgsConstructor
public class ProductStandardRepositoryImpl implements ProductStandardRepository {

    private final ProductStandardMapper mapper;

    @Override
    public Optional<ProductStandard> findById(Long id) {
        ProductStandardDO entity = mapper.selectById(id);
        if (entity == null) return Optional.empty();
        return Optional.of(toDomain(entity));
    }

    @Override
    public List<ProductStandard> findAll() {
        return mapper.selectList(null).stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    @Override
    public void save(ProductStandard domain) {
        ProductStandardDO entity = toEntity(domain);
        if (entity.getId() == null) {
            mapper.insert(entity);
            domain.setId(entity.getId());
        } else {
            mapper.updateById(entity);
        }
    }

    @Override
    public void deleteById(Long id) {
        mapper.deleteById(id);
    }

    @Override
    public List<ProductStandard> findByNameLike(String name) {
        return mapper.selectList(new LambdaQueryWrapper<ProductStandardDO>()
                .like(ProductStandardDO::getName, name))
                .stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    private ProductStandard toDomain(ProductStandardDO entity) {
        ProductStandard domain = new ProductStandard();
        BeanUtils.copyProperties(entity, domain);
        return domain;
    }

    private ProductStandardDO toEntity(ProductStandard domain) {
        ProductStandardDO entity = new ProductStandardDO();
        BeanUtils.copyProperties(domain, entity);
        return entity;
    }
}
