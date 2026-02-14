package com.steelmate.domain.service;

import java.io.InputStream;

/**
 * 文件存储抽象接口
 * 屏蔽 MinIO 和 本地存储 的差异
 */
public interface StorageService {
    
    /**
     * 上传文件
     * @param inputStream 文件流
     * @param fileName 文件名
     * @param contentType 文件类型
     * @return 返回访问路径 (URL 或 相对路径)
     */
    String upload(InputStream inputStream, String fileName, String contentType);

    /**
     * 删除文件
     */
    void delete(String path);

    /**
     * 获取文件访问 URL
     */
    String getUrl(String path);
}
