package com.steelmate.application.service.impl;

import com.itextpdf.html2pdf.HtmlConverter;
import com.steelmate.application.service.ContractService;
import com.steelmate.common.exception.BusinessException;
import com.steelmate.domain.model.order.Order;
import com.steelmate.domain.model.quote.Quote;
import com.steelmate.domain.repository.OrderRepository;
import com.steelmate.domain.repository.QuoteRepository;
import com.steelmate.domain.service.StorageService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.thymeleaf.TemplateEngine;
import org.thymeleaf.context.Context;

import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;

@Service
@RequiredArgsConstructor
public class ContractServiceImpl implements ContractService {

    private final OrderRepository orderRepository;
    private final QuoteRepository quoteRepository;
    private final TemplateEngine templateEngine;
    private final StorageService storageService;
    private final com.steelmate.domain.repository.ProductStandardRepository productRepository;

    private void convertToPdf(String htmlContent, java.io.OutputStream os) {
        com.itextpdf.html2pdf.ConverterProperties props = new com.itextpdf.html2pdf.ConverterProperties();
        com.itextpdf.layout.font.FontProvider fontProvider = new com.itextpdf.layout.font.FontProvider();

        // 尝试添加系统字体 (Windows/Linux/Mac)
        // 优先尝试常见的中文字体路径
        String[] fontPaths = {
                "C:/Windows/Fonts/simsun.ttc", // Windows 宋体
                "C:/Windows/Fonts/msyh.ttf", // Windows 微软雅黑
                "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc", // Linux 文泉驿
                "/System/Library/Fonts/PingFang.ttc" // Mac
        };

        for (String path : fontPaths) {
            try {
                if (new java.io.File(path).exists()) {
                    fontProvider.addFont(path);
                }
            } catch (Exception e) {
                // 忽略加载失败的字体
            }
        }

        // 同时也尝试添加默认系统字体
        fontProvider.addSystemFonts();

        props.setFontProvider(fontProvider);
        HtmlConverter.convertToPdf(htmlContent, os, props);
    }

    @Override
    public String generateContractPdf(Long orderId) {
        // 1. 获取订单数据
        Order order = orderRepository.findById(orderId)
                .orElseThrow(() -> new BusinessException("订单不存在"));

        // 2. 获取关联报价单及明细
        Quote quote = quoteRepository.findById(order.getQuoteId())
                .orElseThrow(() -> new BusinessException("关联报价单不存在"));

        // 3. 准备模板上下文（增强数据）
        Context context = new Context();
        context.setVariable("order", order);
        context.setVariable("quote", quote);
        context.setVariable("items", enrichItems(quote.getItems()));

        // 4. 渲染 HTML
        String htmlContent = templateEngine.process("contract", context);

        // 5. HTML 转 PDF
        try (ByteArrayOutputStream os = new ByteArrayOutputStream()) {
            convertToPdf(htmlContent, os);

            return storageService.upload(
                    new ByteArrayInputStream(os.toByteArray()),
                    "contract-" + order.getOrderNo() + ".pdf",
                    "application/pdf");
        } catch (Exception e) {
            throw new RuntimeException("生成 PDF 失败", e);
        }
    }

    @Override
    public String generateQuotePdf(Long quoteId) {
        // 1. 获取报价单
        Quote quote = quoteRepository.findById(quoteId)
                .orElseThrow(() -> new BusinessException("报价单不存在"));

        // 2. 准备上下文
        Context context = new Context();
        context.setVariable("quote", quote);
        context.setVariable("items", enrichItems(quote.getItems()));

        // 3. 渲染 HTML
        String htmlContent = templateEngine.process("quote", context);

        // 4. HTML 转 PDF
        try (ByteArrayOutputStream os = new ByteArrayOutputStream()) {
            convertToPdf(htmlContent, os);

            return storageService.upload(
                    new ByteArrayInputStream(os.toByteArray()),
                    "quote-" + quote.getQuoteNo() + ".pdf",
                    "application/pdf");
        } catch (Exception e) {
            throw new RuntimeException("生成报价单 PDF 失败", e);
        }
    }

    private java.util.List<java.util.Map<String, Object>> enrichItems(
            java.util.List<com.steelmate.domain.model.quote.QuoteItem> items) {
        java.util.List<java.util.Map<String, Object>> result = new java.util.ArrayList<>();
        if (items == null)
            return result;

        for (com.steelmate.domain.model.quote.QuoteItem item : items) {
            java.util.Map<String, Object> map = new java.util.HashMap<>();
            map.put("targetWeight", item.getTargetWeight());
            map.put("unitPrice", item.getUnitPrice());
            map.put("subtotal", item.getSubtotal());

            com.steelmate.domain.model.product.ProductStandard product = productRepository.findById(item.getProductId())
                    .orElse(null);
            if (product != null) {
                map.put("productName", product.getName());
                map.put("spec", product.getSpec());
                map.put("material", product.getMaterial());
            } else {
                map.put("productName", "未知商品");
                map.put("spec", "-");
                map.put("material", "-");
            }
            result.add(map);
        }
        return result;
    }
}
