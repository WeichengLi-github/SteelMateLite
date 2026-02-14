package com.steelmate.infra.repository.impl;

import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import com.steelmate.domain.model.stock.StockBatch;
import com.steelmate.domain.repository.StockBatchRepository;
import com.steelmate.infra.entity.StockBatchDO;
import com.steelmate.infra.mapper.StockBatchMapper;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.BeanUtils;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;
import java.util.stream.Collectors;

@Repository
@RequiredArgsConstructor
public class StockBatchRepositoryImpl implements StockBatchRepository {

    private final StockBatchMapper mapper;

    @Override
    public Optional<StockBatch> findById(Long id) {
        StockBatchDO entity = mapper.selectById(id);
        if (entity == null)
            return Optional.empty();
        return Optional.of(toDomain(entity));
    }

    @Override
    public void save(StockBatch domain) {
        StockBatchDO entity = toEntity(domain);
        if (entity.getId() == null || entity.getId() == 0) {
            mapper.insert(entity);
            domain.setId(entity.getId());
        } else {
            mapper.updateById(entity);
        }
    }

    @Override
    public List<StockBatch> findByProductId(Long productId) {
        return mapper.selectList(new LambdaQueryWrapper<StockBatchDO>()
                .eq(StockBatchDO::getProductId, productId))
                .stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    @Override
    public List<StockBatch> findAll() {
        return mapper.selectList(null).stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    private StockBatch toDomain(StockBatchDO entity) {
        StockBatch domain = new StockBatch();
        BeanUtils.copyProperties(entity, domain);
        return domain;
    }

    private StockBatchDO toEntity(StockBatch domain) {
        StockBatchDO entity = new StockBatchDO();
        BeanUtils.copyProperties(domain, entity);
        return entity;
    }
}
