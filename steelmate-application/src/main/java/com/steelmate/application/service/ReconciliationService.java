package com.steelmate.application.service;

import com.steelmate.domain.model.quote.SourcingAllocation;
import java.util.List;

public interface ReconciliationService {
    /**
     * 为同行生成分享链接 Token
     */
    String generateShareToken(Long peerId);

    /**
     * 根据 Token 获取待对账列表 (只读视图数据)
     */
    List<SourcingAllocation> getAllocationsByToken(String token);
}
