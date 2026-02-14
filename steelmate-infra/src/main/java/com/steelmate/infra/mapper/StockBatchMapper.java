package com.steelmate.infra.mapper;

import com.baomidou.mybatisplus.core.mapper.BaseMapper;
import com.steelmate.infra.entity.StockBatchDO;
import org.apache.ibatis.annotations.Mapper;

@Mapper
public interface StockBatchMapper extends BaseMapper<StockBatchDO> {
}
