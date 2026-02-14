package com.steelmate.infra.service.storage;

import com.steelmate.domain.service.StorageService;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.stereotype.Service;

import java.io.File;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.nio.file.StandardCopyOption;
import java.util.UUID;

/**
 * 本地文件存储实现 (适用于局域网/单机部署)
 */
@Slf4j
@Service
@ConditionalOnProperty(name = "steelmate.storage.type", havingValue = "local")
public class LocalStorageServiceImpl implements StorageService {

    @Value("${steelmate.storage.local.path:./uploads}")
    private String uploadDir;

    @Value("${steelmate.storage.local.base-url:http://localhost:8080/files/}")
    private String baseUrl;

    @Override
    public String upload(InputStream inputStream, String fileName, String contentType) {
        try {
            String extension = fileName.substring(fileName.lastIndexOf("."));
            String newFileName = UUID.randomUUID().toString() + extension;
            
            Path directory = Paths.get(uploadDir);
            if (!Files.exists(directory)) {
                Files.createDirectories(directory);
            }

            Path filePath = directory.resolve(newFileName);
            Files.copy(inputStream, filePath, StandardCopyOption.REPLACE_EXISTING);
            
            return newFileName; 
        } catch (Exception e) {
            throw new RuntimeException("本地文件上传失败", e);
        }
    }

    @Override
    public void delete(String path) {
        try {
            Files.deleteIfExists(Paths.get(uploadDir).resolve(path));
        } catch (Exception e) {
            log.error("删除文件失败: {}", path, e);
        }
    }

    @Override
    public String getUrl(String path) {
        return baseUrl + path;
    }
}
