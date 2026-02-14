package com.steelmate.infra.service.storage;

import com.steelmate.domain.service.StorageService;
import io.minio.MinioClient;
import io.minio.PutObjectArgs;
import io.minio.RemoveObjectArgs;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.stereotype.Service;

import java.io.InputStream;
import java.util.UUID;

/**
 * MinIO 文件存储实现 (适用于云端/服务器部署)
 */
@Service
@RequiredArgsConstructor
@ConditionalOnProperty(name = "steelmate.storage.type", havingValue = "minio")
public class MinioStorageServiceImpl implements StorageService {

    private final MinioClient minioClient;

    @Value("${steelmate.storage.minio.bucket}")
    private String bucketName;

    @Value("${steelmate.storage.minio.endpoint}")
    private String endpoint;

    @Override
    public String upload(InputStream inputStream, String fileName, String contentType) {
        try {
            String extension = fileName.substring(fileName.lastIndexOf("."));
            String objectName = UUID.randomUUID().toString() + extension;

            minioClient.putObject(
                PutObjectArgs.builder()
                    .bucket(bucketName)
                    .object(objectName)
                    .stream(inputStream, inputStream.available(), -1)
                    .contentType(contentType)
                    .build()
            );
            return objectName;
        } catch (Exception e) {
            throw new RuntimeException("MinIO 上传失败", e);
        }
    }

    @Override
    public void delete(String path) {
        try {
            minioClient.removeObject(
                RemoveObjectArgs.builder().bucket(bucketName).object(path).build()
            );
        } catch (Exception e) {
            throw new RuntimeException("MinIO 删除失败", e);
        }
    }

    @Override
    public String getUrl(String path) {
        return endpoint + "/" + bucketName + "/" + path;
    }
}
