package com.steelmate.application.service.impl;

import com.steelmate.application.service.CustomerService;
import com.steelmate.domain.model.customer.Customer;
import com.steelmate.domain.repository.CustomerRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;

@Service
@RequiredArgsConstructor
public class CustomerServiceImpl implements CustomerService {

    private final CustomerRepository repository;

    @Override
    public List<Customer> listAll() {
        return repository.findAll();
    }

    @Override
    public Customer getById(Long id) {
        return repository.findById(id).orElse(null);
    }

    @Override
    @Transactional
    public void save(Customer customer) {
        repository.save(customer);
    }

    @Override
    @Transactional
    public void delete(Long id) {
        repository.deleteById(id);
    }

    @Override
    public List<Customer> searchByName(String name) {
        return repository.findByNameLike(name);
    }
}
