package com.steelmate.admin.controller;

import com.steelmate.application.service.CustomerService;
import com.steelmate.common.api.Result;
import com.steelmate.domain.model.customer.Customer;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/v1/customers")
@RequiredArgsConstructor
public class CustomerController {

    private final CustomerService service;

    @GetMapping
    public Result<List<Customer>> list() {
        return Result.success(service.listAll());
    }

    @GetMapping("/{id}")
    public Result<Customer> get(@PathVariable Long id) {
        return Result.success(service.getById(id));
    }

    @PostMapping
    public Result<Void> save(@RequestBody Customer customer) {
        service.save(customer);
        return Result.success();
    }

    @DeleteMapping("/{id}")
    public Result<Void> delete(@PathVariable Long id) {
        service.delete(id);
        return Result.success();
    }

    @GetMapping("/search")
    public Result<List<Customer>> search(@RequestParam String name) {
        return Result.success(service.searchByName(name));
    }
}
