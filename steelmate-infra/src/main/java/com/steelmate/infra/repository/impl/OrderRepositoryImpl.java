package com.steelmate.infra.repository.impl;

import com.steelmate.domain.model.order.Order;
import com.steelmate.domain.repository.OrderRepository;
import com.steelmate.domain.repository.QuoteRepository;
import com.steelmate.infra.entity.OrderDO;
import com.steelmate.infra.mapper.OrderMapper;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.BeanUtils;
import org.springframework.stereotype.Repository;

import java.util.Optional;
import java.util.List;
import java.util.stream.Collectors;

@Repository
@RequiredArgsConstructor
public class OrderRepositoryImpl implements OrderRepository {

    private final OrderMapper mapper;
    private final QuoteRepository quoteRepository;

    @Override
    public Optional<Order> findById(Long id) {
        OrderDO entity = mapper.selectById(id);
        if (entity == null)
            return Optional.empty();

        Order order = toDomain(entity);

        // Enrich with items from Quote
        if (order.getQuoteId() != null) {
            quoteRepository.findById(order.getQuoteId()).ifPresent(quote -> {
                order.setItems(quote.getItems());
            });
        }

        return Optional.of(order);
    }

    @Override
    public List<Order> findAll() {
        return mapper.selectList(null).stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    @Override
    public void save(Order domain) {
        OrderDO entity = toEntity(domain);
        if (entity.getId() == null) {
            mapper.insert(entity);
            domain.setId(entity.getId());
        } else {
            mapper.updateById(entity);
        }
    }

    private Order toDomain(OrderDO entity) {
        Order domain = new Order();
        BeanUtils.copyProperties(entity, domain);
        return domain;
    }

    private OrderDO toEntity(Order domain) {
        OrderDO entity = new OrderDO();
        BeanUtils.copyProperties(domain, entity);
        return entity;
    }
}
