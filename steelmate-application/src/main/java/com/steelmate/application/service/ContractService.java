package com.steelmate.application.service;

public interface ContractService {
    /**
     * 为订单生成 PDF 合同
     */
    String generateContractPdf(Long orderId);

    /**
     * 为报价单生成 PDF (用于发送给客户确认)
     */
    String generateQuotePdf(Long quoteId);
}
