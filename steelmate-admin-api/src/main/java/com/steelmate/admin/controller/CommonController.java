package com.steelmate.admin.controller;

import com.steelmate.common.api.Result;
import com.steelmate.domain.service.StorageService;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.multipart.MultipartFile;

import java.io.IOException;
import java.util.HashMap;
import java.util.Map;

@RestController
@RequestMapping("/api/v1/common")
@RequiredArgsConstructor
public class CommonController {

    private final StorageService storageService;

    @PostMapping("/upload")
    public Result<Map<String, String>> upload(@RequestParam("file") MultipartFile file) throws IOException {
        String path = storageService.upload(file.getInputStream(), file.getOriginalFilename(), file.getContentType());
        Map<String, String> result = new HashMap<>();
        result.put("path", path);
        result.put("url", storageService.getUrl(path));
        return Result.success(result);
    }
}
