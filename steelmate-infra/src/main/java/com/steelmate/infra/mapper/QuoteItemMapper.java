package com.steelmate.infra.mapper;

import com.baomidou.mybatisplus.core.mapper.BaseMapper;
import com.steelmate.infra.entity.QuoteItemDO;
import org.apache.ibatis.annotations.Mapper;

@Mapper
public interface QuoteItemMapper extends BaseMapper<QuoteItemDO> {
}
