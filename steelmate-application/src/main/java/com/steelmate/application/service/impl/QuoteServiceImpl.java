package com.steelmate.application.service.impl;

import com.steelmate.application.service.QuoteService;
import com.steelmate.domain.model.quote.Quote;
import com.steelmate.domain.model.quote.QuoteItem;
import com.steelmate.domain.repository.QuoteRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.math.RoundingMode;

@Service
@RequiredArgsConstructor
public class QuoteServiceImpl implements QuoteService {

    private final QuoteRepository quoteRepository;

    @Override
    public void calculateCompositePrice(QuoteItem item) {
        if (item.getAllocations() == null || item.getAllocations().isEmpty()) {
            return;
        }

        // 1. 计算总成本 = SUM(分配重量 * 成本单价)
        BigDecimal totalCostAmount = item.getAllocations().stream()
                .map(alloc -> alloc.getAllocatedWeight().multiply(alloc.getCostPrice()))
                .reduce(BigDecimal.ZERO, BigDecimal::add);

        // 2. 计算平均成本
        if (item.getTargetWeight() != null && item.getTargetWeight().compareTo(BigDecimal.ZERO) > 0) {
            BigDecimal averageCost = totalCostAmount.divide(item.getTargetWeight(), 2, RoundingMode.HALF_UP);

            // 3. 根据策略计算售价
            if ("MARGIN".equals(item.getPriceStrategy()) && item.getMarginRate() != null) {
                // 售价 = 平均成本 * (1 + 利润比)
                BigDecimal multiplier = BigDecimal.ONE.add(item.getMarginRate());
                item.setUnitPrice(averageCost.multiply(multiplier).setScale(2, RoundingMode.HALF_UP));
            }
        }

        // 4. 计算明细小计
        item.calculateSubtotal();
    }

    @Override
    @Transactional(rollbackFor = Exception.class)
    public void saveQuote(Quote quote) {
        // 1. 生成报价单号 (业务规则: QUOTE-当前毫秒)
        if (quote.getQuoteNo() == null || quote.getQuoteNo().isEmpty()) {
            quote.setQuoteNo("QT-" + System.currentTimeMillis());
        }

        // 2. 设置初始状态
        if (quote.getStatus() == null) {
            quote.setStatus("DRAFT");
        }

        // 3. 汇总总重和总金额
        quote.calculateTotals();

        // 4. 保存
        quoteRepository.save(quote);
    }

    @Override
    public Quote getQuoteById(Long id) {
        return quoteRepository.findById(id).orElse(null);
    }

    @Override
    public java.util.List<Quote> getQuotes(String status) {
        if (status != null && !status.isEmpty()) {
            return quoteRepository.findByStatus(status);
        }
        return quoteRepository.findAll();
    }
}
