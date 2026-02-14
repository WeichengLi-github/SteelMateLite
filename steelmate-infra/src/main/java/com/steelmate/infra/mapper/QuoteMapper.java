package com.steelmate.infra.mapper;

import com.baomidou.mybatisplus.core.mapper.BaseMapper;
import com.steelmate.infra.entity.QuoteDO;
import org.apache.ibatis.annotations.Mapper;

@Mapper
public interface QuoteMapper extends BaseMapper<QuoteDO> {
}
