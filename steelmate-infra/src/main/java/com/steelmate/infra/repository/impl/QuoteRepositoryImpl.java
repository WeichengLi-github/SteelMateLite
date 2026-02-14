package com.steelmate.infra.repository.impl;

import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import com.steelmate.domain.model.quote.Quote;
import com.steelmate.domain.model.quote.QuoteItem;
import com.steelmate.domain.model.quote.SourcingAllocation;
import com.steelmate.domain.repository.QuoteRepository;
import com.steelmate.infra.entity.QuoteDO;
import com.steelmate.infra.entity.QuoteItemDO;
import com.steelmate.infra.entity.SourcingAllocationDO;
import com.steelmate.infra.mapper.ProductStandardMapper;
import com.steelmate.infra.mapper.QuoteItemMapper;
import com.steelmate.infra.mapper.QuoteMapper;
import com.steelmate.infra.mapper.SourcingAllocationMapper;
import com.steelmate.infra.entity.ProductStandardDO;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.BeanUtils;
import org.springframework.stereotype.Repository;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;
import java.util.Optional;
import java.util.stream.Collectors;

@Repository
@RequiredArgsConstructor
public class QuoteRepositoryImpl implements QuoteRepository {

    private final QuoteMapper quoteMapper;
    private final QuoteItemMapper quoteItemMapper;
    private final SourcingAllocationMapper sourcingAllocationMapper;
    private final ProductStandardMapper productStandardMapper;

    @Override
    public Optional<Quote> findById(Long id) {
        QuoteDO quoteDO = quoteMapper.selectById(id);
        if (quoteDO == null)
            return Optional.empty();

        Quote quote = toDomain(quoteDO);

        // Load items
        List<QuoteItemDO> itemDOs = quoteItemMapper.selectList(
                new LambdaQueryWrapper<QuoteItemDO>().eq(QuoteItemDO::getQuoteId, id));

        List<QuoteItem> items = itemDOs.stream().map(itemDO -> {
            QuoteItem item = toDomain(itemDO);

            // Enrich with product name and spec
            ProductStandardDO productDO = productStandardMapper.selectById(itemDO.getProductId());
            if (productDO != null) {
                item.setProductName(productDO.getName());
                item.setSpec(productDO.getSpec());
            }

            // Load allocations for each item
            List<SourcingAllocationDO> allocationDOs = sourcingAllocationMapper.selectList(
                    new LambdaQueryWrapper<SourcingAllocationDO>().eq(SourcingAllocationDO::getQuoteItemId,
                            itemDO.getId()));
            item.setAllocations(allocationDOs.stream().map(this::toDomain).collect(Collectors.toList()));
            return item;
        }).collect(Collectors.toList());

        quote.setItems(items);
        return Optional.of(quote);
    }

    @Override
    public List<Quote> findAll() {
        return quoteMapper.selectList(null).stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    @Override
    public List<Quote> findByStatus(String status) {
        return quoteMapper.selectList(new LambdaQueryWrapper<QuoteDO>().eq(QuoteDO::getStatus, status))
                .stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    @Override
    @Transactional(rollbackFor = Exception.class)
    public void save(Quote domain) {
        QuoteDO quoteDO = toEntity(domain);
        if (quoteDO.getId() == null) {
            quoteMapper.insert(quoteDO);
            domain.setId(quoteDO.getId());
        } else {
            quoteMapper.updateById(quoteDO);
            // Clean up existing items and allocations to support full update
            List<QuoteItemDO> existingItems = quoteItemMapper.selectList(
                    new LambdaQueryWrapper<QuoteItemDO>().eq(QuoteItemDO::getQuoteId, quoteDO.getId()));
            for (QuoteItemDO item : existingItems) {
                sourcingAllocationMapper.delete(
                        new LambdaQueryWrapper<SourcingAllocationDO>().eq(SourcingAllocationDO::getQuoteItemId,
                                item.getId()));
            }
            quoteItemMapper.delete(
                    new LambdaQueryWrapper<QuoteItemDO>().eq(QuoteItemDO::getQuoteId, quoteDO.getId()));
        }

        // Save items and allocations
        if (domain.getItems() != null) {
            for (QuoteItem item : domain.getItems()) {
                item.setQuoteId(domain.getId());
                QuoteItemDO itemDO = toEntity(item);
                quoteItemMapper.insert(itemDO);
                item.setId(itemDO.getId());

                if (item.getAllocations() != null) {
                    for (SourcingAllocation allocation : item.getAllocations()) {
                        allocation.setQuoteItemId(item.getId());
                        SourcingAllocationDO allocationDO = toEntity(allocation);
                        sourcingAllocationMapper.insert(allocationDO);
                        allocation.setId(allocationDO.getId());
                    }
                }
            }
        }
    }

    private Quote toDomain(QuoteDO entity) {
        Quote domain = new Quote();
        BeanUtils.copyProperties(entity, domain);
        return domain;
    }

    private QuoteDO toEntity(Quote domain) {
        QuoteDO entity = new QuoteDO();
        BeanUtils.copyProperties(domain, entity);
        return entity;
    }

    private QuoteItem toDomain(QuoteItemDO entity) {
        QuoteItem domain = new QuoteItem();
        BeanUtils.copyProperties(entity, domain);
        return domain;
    }

    private QuoteItemDO toEntity(QuoteItem domain) {
        QuoteItemDO entity = new QuoteItemDO();
        BeanUtils.copyProperties(domain, entity);
        return entity;
    }

    private SourcingAllocation toDomain(SourcingAllocationDO entity) {
        SourcingAllocation domain = new SourcingAllocation();
        BeanUtils.copyProperties(entity, domain);
        return domain;
    }

    private SourcingAllocationDO toEntity(SourcingAllocation domain) {
        SourcingAllocationDO entity = new SourcingAllocationDO();
        BeanUtils.copyProperties(domain, entity);
        return entity;
    }
}
