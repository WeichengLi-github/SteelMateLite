package com.steelmate.admin.config;

import com.fasterxml.jackson.databind.ser.std.ToStringSerializer;
import org.springframework.boot.autoconfigure.jackson.Jackson2ObjectMapperBuilderCustomizer;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

import java.math.BigInteger;

@Configuration
public class JacksonConfig {

    /**
     * Jackson全局配置：将Long类型序列化为String，防止前端 JavaScript 丢失精度
     */
    @Bean
    public Jackson2ObjectMapperBuilderCustomizer jackson2ObjectMapperBuilderCustomizer() {
        return jacksonBuilder -> {
            // 将 Long 和 BigInteger 类型序列化为 String
            jacksonBuilder.serializerByType(Long.class, ToStringSerializer.instance);
            jacksonBuilder.serializerByType(Long.TYPE, ToStringSerializer.instance);
            jacksonBuilder.serializerByType(BigInteger.class, ToStringSerializer.instance);
        };
    }
}
