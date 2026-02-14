package com.steelmate.application.service;

import com.steelmate.domain.model.quote.Quote;
import com.steelmate.domain.model.quote.QuoteItem;

public interface QuoteService {
    /**
     * 计算组合货源价格
     */
    void calculateCompositePrice(QuoteItem item);

    /**
     * 保存报价单
     */
    void saveQuote(Quote quote);

    /**
     * 根据ID获取报价单
     */
    Quote getQuoteById(Long id);

    /**
     * 获取报价单列表
     */
    java.util.List<Quote> getQuotes(String status);
}
