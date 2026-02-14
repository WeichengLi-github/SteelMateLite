package com.steelmate.domain.repository;

import com.steelmate.domain.model.order.Order;
import java.util.Optional;
import java.util.List;

public interface OrderRepository {
    Optional<Order> findById(Long id);

    List<Order> findAll();

    void save(Order order);
}
