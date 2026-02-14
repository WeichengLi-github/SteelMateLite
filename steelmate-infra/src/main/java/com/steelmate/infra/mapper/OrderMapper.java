package com.steelmate.infra.mapper;

import com.baomidou.mybatisplus.core.mapper.BaseMapper;
import com.steelmate.infra.entity.OrderDO;
import org.apache.ibatis.annotations.Mapper;

@Mapper
public interface OrderMapper extends BaseMapper<OrderDO> {
}
