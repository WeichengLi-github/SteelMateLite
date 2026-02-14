package com.steelmate.admin.controller;

import com.steelmate.application.service.QuoteService;
import com.steelmate.common.api.Result;
import com.steelmate.domain.model.quote.Quote;
import com.steelmate.domain.model.quote.QuoteItem;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/v1/quotes")
@RequiredArgsConstructor
public class QuoteController {

    private final QuoteService quoteService;

    @PostMapping
    public Result<Void> save(@RequestBody Quote quote) {
        quoteService.saveQuote(quote);
        return Result.success();
    }

    @GetMapping
    public Result<java.util.List<Quote>> list(@RequestParam(required = false) String status) {
        return Result.success(quoteService.getQuotes(status));
    }

    @GetMapping("/{id}")
    public Result<Quote> get(@PathVariable Long id) {
        return Result.success(quoteService.getQuoteById(id));
    }

    @PostMapping("/calculate")
    public Result<QuoteItem> calculate(@RequestBody QuoteItem item) {
        quoteService.calculateCompositePrice(item);
        return Result.success(item);
    }

    private final com.steelmate.application.service.ContractService contractService;

    @GetMapping("/{id}/pdf")
    public Result<java.util.Map<String, String>> getPdf(@PathVariable Long id) {
        String path = contractService.generateQuotePdf(id);
        java.util.Map<String, String> res = new java.util.HashMap<>();
        res.put("path", path);
        res.put("url", "/files/" + path);
        return Result.success(res);
    }
}
