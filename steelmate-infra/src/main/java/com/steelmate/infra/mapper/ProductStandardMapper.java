package com.steelmate.infra.mapper;

import com.baomidou.mybatisplus.core.mapper.BaseMapper;
import com.steelmate.infra.entity.ProductStandardDO;
import org.apache.ibatis.annotations.Mapper;

@Mapper
public interface ProductStandardMapper extends BaseMapper<ProductStandardDO> {
}
