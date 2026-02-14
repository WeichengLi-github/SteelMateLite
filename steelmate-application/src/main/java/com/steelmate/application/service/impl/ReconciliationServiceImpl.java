package com.steelmate.application.service.impl;

import com.steelmate.application.service.ReconciliationService;
import com.steelmate.common.exception.BusinessException;
import com.steelmate.domain.model.quote.SourcingAllocation;
import com.steelmate.infra.entity.ReconciliationLinkDO;
import com.steelmate.infra.mapper.ReconciliationLinkMapper;
import com.steelmate.infra.mapper.SourcingAllocationMapper;
import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.time.LocalDateTime;
import java.util.List;
import java.util.UUID;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
public class ReconciliationServiceImpl implements ReconciliationService {

    private final ReconciliationLinkMapper linkMapper;
    // 这里直接注入 Mapper 快速实现
    private final SourcingAllocationMapper allocationMapper;

    @Override
    public String generateShareToken(Long peerId) {
        String token = UUID.randomUUID().toString().replace("-", "");
        
        ReconciliationLinkDO link = new ReconciliationLinkDO();
        link.setPeerId(peerId);
        link.setToken(token);
        link.setExpireAt(LocalDateTime.now().plusDays(30)); // 默认30天有效
        
        linkMapper.insert(link);
        return token;
    }

    @Override
    public List<SourcingAllocation> getAllocationsByToken(String token) {
        // 1. 校验 Token
        ReconciliationLinkDO link = linkMapper.selectOne(
            new LambdaQueryWrapper<ReconciliationLinkDO>().eq(ReconciliationLinkDO::getToken, token)
        );

        if (link == null || link.getExpireAt().isBefore(LocalDateTime.now())) {
            throw new BusinessException("链接已失效或不存在");
        }

        // 2. 查询该同行的调货记录 (TODO: 转 Domain)
        return null; 
    }
}
