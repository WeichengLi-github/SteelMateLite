package com.steelmate.application.service.impl;

import com.steelmate.application.service.OrderService;
import com.steelmate.common.exception.BusinessException;
import com.steelmate.domain.model.order.Order;
import com.steelmate.domain.model.quote.Quote;
import com.steelmate.domain.model.quote.QuoteItem;
import com.steelmate.domain.model.stock.StockBatch;
import com.steelmate.domain.repository.QuoteRepository;
import com.steelmate.domain.repository.StockBatchRepository;
import com.steelmate.domain.repository.OrderRepository;
import com.steelmate.infra.entity.InventoryCheckTaskDO;
import com.steelmate.infra.mapper.InventoryCheckTaskMapper;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;

@Service
@RequiredArgsConstructor
public class OrderServiceImpl implements OrderService {

    private final QuoteRepository quoteRepository;
    private final StockBatchRepository stockRepository;
    private final OrderRepository orderRepository;
    private final InventoryCheckTaskMapper checkTaskMapper;

    @Override
    @Transactional
    public Order convertQuoteToOrder(Long quoteId) {
        // 1. 获取报价单及其明细
        Quote quote = quoteRepository.findById(quoteId)
                .orElseThrow(() -> new BusinessException("报价单不存在"));

        if ("CONVERTED".equals(quote.getStatus())) {
            throw new BusinessException("该报价单已转过订单，请勿重复操作");
        }

        // 2. 创建订单实体
        Order order = new Order();
        order.setOrderNo("ORD-" + System.currentTimeMillis());
        order.setQuoteId(quoteId);
        order.setCustomerName(quote.getCustomerName());
        order.setTotalAmount(quote.getTotalAmount());
        order.setStatus("LOCKED");

        // 3. 核心：执行库存锁定 (针对所有 STOCK 来源)
        for (QuoteItem item : quote.getItems()) {
            item.getAllocations().stream()
                    .filter(alloc -> "STOCK".equals(alloc.getSourceType()))
                    .forEach(alloc -> {
                        StockBatch batch = stockRepository.findById(alloc.getSourceId())
                                .orElseThrow(() -> new BusinessException("批次不存在：" + alloc.getSourceId()));
                        // 调用领域模型内部的 lock 方法（含余额检查）
                        batch.lock(alloc.getAllocatedWeight());
                        // 持久化更新
                        stockRepository.save(batch);
                    });
        }

        // 4. 更新报价单状态
        quote.setStatus("CONVERTED");
        quoteRepository.save(quote);

        // 5. 保存订单
        orderRepository.save(order);

        return order;
    }

    @Override
    public List<Order> findAllOrders() {
        return orderRepository.findAll();
    }

    @Override
    @Transactional
    public void confirmShipment(Long orderId) {
        // 1. 获取订单
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new BusinessException("订单不存在"));

        if (!"LOCKED".equals(order.getStatus())) {
            throw new BusinessException("只有已锁定的订单才能发货");
        }

        // 2. 获取关联的报价明细（为了找到货源分配）
        Quote quote = quoteRepository.findById(order.getQuoteId())
                .orElseThrow(() -> new BusinessException("来源报价单不存在"));

        // 3. 执行物理核销
        for (QuoteItem item : quote.getItems()) {
            item.getAllocations().stream()
                    .filter(alloc -> "STOCK".equals(alloc.getSourceType()))
                    .forEach(alloc -> {
                        StockBatch batch = stockRepository.findById(alloc.getSourceId())
                                .orElseThrow(() -> new BusinessException("批次不存在"));

                        // 调用领域模型的物理发货逻辑（同时扣减 current 和 locked）
                        batch.ship(alloc.getAllocatedWeight());
                        stockRepository.save(batch);

                        // 4. 生成理货提醒
                        InventoryCheckTaskDO task = new InventoryCheckTaskDO();
                        task.setBatchId(batch.getId());
                        task.setOrderId(orderId);
                        task.setStatus("TODO");
                        task.setCreatedAt(java.time.LocalDateTime.now());
                        checkTaskMapper.insert(task);
                    });
        }

        // 5. 更新订单状态
        order.setStatus("SHIPPED");
        orderRepository.save(order);
    }

    @Override
    public Order findOrderById(Long id) {
        Order order = orderRepository.findById(id)
                .orElseThrow(() -> new BusinessException("订单不存在"));
        // 确保关联数据加载（如果需要的话，比如 items）
        // 这里 JPA 默认 lazy load，如果 Controller 直接转 JSON 可能会有 session closed 问题
        // 但是 Order 实体里 items 是 EAGER 还是 LAZY？通常为了详情页，需要确保 items 被加载。
        // 甚至需要加载 shipments
        return order;
    }
}
