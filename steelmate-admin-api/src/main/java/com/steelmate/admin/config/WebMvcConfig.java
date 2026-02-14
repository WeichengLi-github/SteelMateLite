package com.steelmate.admin.config;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.servlet.config.annotation.ResourceHandlerRegistry;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;

import java.io.File;

@Configuration
public class WebMvcConfig implements WebMvcConfigurer {

    @Value("${steelmate.storage.local.path:./uploads}")
    private String uploadPath;

    @Override
    public void addResourceHandlers(ResourceHandlerRegistry registry) {
        // 获取绝对路径
        File file = new File(uploadPath);
        String absolutePath = file.getAbsolutePath();

        // 确保文件夹存在
        if (!file.exists()) {
            file.mkdirs();
        }

        // 映射 /files/** 到本地文件夹
        // 注意：Windows 下路径需要以 file:/// 开头
        String location = "file:" + absolutePath + File.separator;
        if (!location.endsWith(File.separator)) {
            location += File.separator;
        }

        registry.addResourceHandler("/files/**")
                .addResourceLocations(location);
    }
}
