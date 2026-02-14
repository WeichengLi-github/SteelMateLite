package com.steelmate.domain.repository;

import com.steelmate.domain.model.customer.Customer;
import java.util.List;
import java.util.Optional;

public interface CustomerRepository {
    Optional<Customer> findById(Long id);
    List<Customer> findAll();
    void save(Customer customer);
    void deleteById(Long id);
    List<Customer> findByNameLike(String name);
}
