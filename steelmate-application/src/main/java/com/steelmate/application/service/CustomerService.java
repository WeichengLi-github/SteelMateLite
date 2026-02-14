package com.steelmate.application.service;

import com.steelmate.domain.model.customer.Customer;
import java.util.List;

public interface CustomerService {
    List<Customer> listAll();
    Customer getById(Long id);
    void save(Customer customer);
    void delete(Long id);
    List<Customer> searchByName(String name);
}
