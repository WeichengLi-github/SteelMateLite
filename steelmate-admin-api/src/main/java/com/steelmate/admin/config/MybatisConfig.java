package com.steelmate.admin.config;

import org.mybatis.spring.annotation.MapperScan;
import org.springframework.context.annotation.Configuration;

@Configuration
@MapperScan("com.steelmate.infra.mapper")
public class MybatisConfig {
}
