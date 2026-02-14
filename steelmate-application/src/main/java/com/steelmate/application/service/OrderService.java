package com.steelmate.application.service;

import com.steelmate.domain.model.order.Order;
import java.util.List;

public interface OrderService {
    /**
     * 报价单转订单 (触发库存锁定)
     */
    Order convertQuoteToOrder(Long quoteId);

    /**
     * 获取所有订单
     */
    List<Order> findAllOrders();

    /**
     * 确认发货 (触发库存核销)
     */
    void confirmShipment(Long orderId);

    /**
     * 根据ID获取订单
     */
    Order findOrderById(Long id);
}
