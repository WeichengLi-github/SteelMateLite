package com.steelmate.admin.controller;

import com.steelmate.application.service.OrderService;
import com.steelmate.common.api.Result;
import com.steelmate.domain.model.order.Order;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/v1/orders")
@RequiredArgsConstructor
public class OrderController {

    private final OrderService orderService;

    @GetMapping
    public Result<List<Order>> list() {
        return Result.success(orderService.findAllOrders());
    }

    @GetMapping("/{id}")
    public Result<Order> get(@PathVariable Long id) {
        return Result.success(orderService.findOrderById(id));
    }

    @PostMapping("/convert/{quoteId}")
    public Result<Order> convert(@PathVariable Long quoteId) {
        return Result.success(orderService.convertQuoteToOrder(quoteId));
    }

    private final com.steelmate.application.service.ContractService contractService;

    @PostMapping("/ship/{orderId}")
    public Result<Void> ship(@PathVariable Long orderId) {
        orderService.confirmShipment(orderId);
        return Result.success();
    }

    @GetMapping("/{id}/contract")
    public Result<java.util.Map<String, String>> getContract(@PathVariable Long id) {
        String path = contractService.generateContractPdf(id);
        java.util.Map<String, String> res = new java.util.HashMap<>();
        res.put("path", path);
        res.put("url", "/files/" + path);
        return Result.success(res);
    }
}
