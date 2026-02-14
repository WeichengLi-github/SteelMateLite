package com.steelmate.admin.controller;

import com.steelmate.application.dto.StockInRequest;
import com.steelmate.application.service.StockInService;
import com.steelmate.common.api.Result;
import com.steelmate.domain.model.stock.StockBatch;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/v1/stock")
@RequiredArgsConstructor
public class StockController {

    private final StockInService stockInService;

    @PostMapping("/in")
    public Result<StockBatch> stockIn(@RequestBody StockInRequest request) {
        return Result.success(stockInService.executeStockIn(request));
    }

    @GetMapping("/batches")
    public Result<java.util.List<StockBatch>> getBatches(
            @org.springframework.web.bind.annotation.RequestParam(required = false) Long productId) {
        return Result.success(stockInService.getBatches(productId));
    }

    private final com.steelmate.infra.mapper.InventoryCheckTaskMapper checkTaskMapper;
    private final com.steelmate.infra.mapper.StockBatchMapper batchMapper;
    private final com.steelmate.infra.mapper.OrderMapper orderMapper;

    @GetMapping("/check-tasks")
    public Result<List<java.util.Map<String, Object>>> getCheckTasks() {
        List<com.steelmate.infra.entity.InventoryCheckTaskDO> tasks = checkTaskMapper.selectList(
                new com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper<com.steelmate.infra.entity.InventoryCheckTaskDO>()
                        .eq(com.steelmate.infra.entity.InventoryCheckTaskDO::getStatus, "TODO"));

        List<java.util.Map<String, Object>> result = new java.util.ArrayList<>();
        for (com.steelmate.infra.entity.InventoryCheckTaskDO task : tasks) {
            java.util.Map<String, Object> map = new java.util.HashMap<>();
            map.put("id", task.getId());
            map.put("batchId", task.getBatchId());
            map.put("orderId", task.getOrderId());

            com.steelmate.infra.entity.StockBatchDO batch = batchMapper.selectById(task.getBatchId());
            if (batch != null) {
                map.put("batchNo", batch.getBatchNo());
            }

            com.steelmate.infra.entity.OrderDO order = orderMapper.selectById(task.getOrderId());
            if (order != null) {
                map.put("orderNo", order.getOrderNo());
            }
            map.put("description", "发货理货确认");
            result.add(map);
        }
        return Result.success(result);
    }

    @PostMapping("/check-tasks/complete/{taskId}")
    public Result<Void> completeTask(@PathVariable Long taskId, @RequestBody java.util.Map<String, String> data) {
        com.steelmate.infra.entity.InventoryCheckTaskDO task = checkTaskMapper.selectById(taskId);
        if (task != null) {
            task.setStatus("DONE");
            checkTaskMapper.updateById(task);

            // 同时更新相关批次的最新图片
            String imagePath = data.get("imagePath");
            if (imagePath != null && !imagePath.isEmpty()) {
                StockBatch batch = stockInService.getBatches(null).stream()
                        .filter(b -> b.getId().equals(task.getBatchId()))
                        .findFirst().orElse(null);
                if (batch != null) {
                    batch.setLatestImagePath(imagePath);
                    stockInService.updateBatch(batch);
                }
            }
        }
        return Result.success();
    }

    @GetMapping("/summary")
    public Result<java.util.Map<String, Object>> getSummary() {
        List<StockBatch> batches = stockInService.getBatches(null);

        java.math.BigDecimal totalWeight = java.math.BigDecimal.ZERO;
        java.math.BigDecimal totalValue = java.math.BigDecimal.ZERO;
        int batchCount = batches.size();

        for (StockBatch batch : batches) {
            java.math.BigDecimal availableWeight = batch.getCurrentWeight().subtract(batch.getLockedWeight());
            if (availableWeight.compareTo(java.math.BigDecimal.ZERO) > 0) {
                totalWeight = totalWeight.add(availableWeight);
                // 简单估值：可用重量 * 进货价
                if (batch.getPurchasePrice() != null) {
                    totalValue = totalValue.add(availableWeight.multiply(batch.getPurchasePrice()));
                }
            }
        }

        java.util.Map<String, Object> summary = new java.util.HashMap<>();
        summary.put("totalWeight", totalWeight.setScale(3, java.math.RoundingMode.HALF_UP));
        summary.put("totalValue", totalValue.setScale(2, java.math.RoundingMode.HALF_UP));
        summary.put("batchCount", batchCount);

        return Result.success(summary);
    }
}
