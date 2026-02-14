package com.steelmate.admin.controller;

import com.steelmate.application.service.ProductStandardService;
import com.steelmate.common.api.Result;
import com.steelmate.domain.model.product.ProductStandard;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/v1/products")
@RequiredArgsConstructor
public class ProductStandardController {

    private final ProductStandardService service;

    @GetMapping
    public Result<List<ProductStandard>> list() {
        return Result.success(service.listAll());
    }

    @GetMapping("/{id}")
    public Result<ProductStandard> get(@PathVariable Long id) {
        return Result.success(service.getById(id));
    }

    @PostMapping
    public Result<Void> save(@RequestBody ProductStandard productStandard) {
        service.save(productStandard);
        return Result.success();
    }

    @DeleteMapping("/{id}")
    public Result<Void> delete(@PathVariable Long id) {
        service.delete(id);
        return Result.success();
    }

    @GetMapping("/search")
    public Result<List<ProductStandard>> search(@RequestParam String name) {
        return Result.success(service.searchByName(name));
    }
}
