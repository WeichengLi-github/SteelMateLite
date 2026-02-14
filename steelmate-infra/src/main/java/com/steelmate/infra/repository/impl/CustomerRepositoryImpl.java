package com.steelmate.infra.repository.impl;

import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import com.steelmate.domain.model.customer.Customer;
import com.steelmate.domain.repository.CustomerRepository;
import com.steelmate.infra.entity.CustomerDO;
import com.steelmate.infra.mapper.CustomerMapper;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.BeanUtils;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;
import java.util.stream.Collectors;

@Repository
@RequiredArgsConstructor
public class CustomerRepositoryImpl implements CustomerRepository {

    private final CustomerMapper mapper;

    @Override
    public Optional<Customer> findById(Long id) {
        CustomerDO entity = mapper.selectById(id);
        if (entity == null) return Optional.empty();
        return Optional.of(toDomain(entity));
    }

    @Override
    public List<Customer> findAll() {
        return mapper.selectList(null).stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    @Override
    public void save(Customer domain) {
        CustomerDO entity = toEntity(domain);
        if (entity.getId() == null) {
            mapper.insert(entity);
            domain.setId(entity.getId());
        } else {
            mapper.updateById(entity);
        }
    }

    @Override
    public void deleteById(Long id) {
        mapper.deleteById(id);
    }

    @Override
    public List<Customer> findByNameLike(String name) {
        return mapper.selectList(new LambdaQueryWrapper<CustomerDO>()
                .like(CustomerDO::getCompanyName, name))
                .stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    private Customer toDomain(CustomerDO entity) {
        Customer domain = new Customer();
        BeanUtils.copyProperties(entity, domain);
        return domain;
    }

    private CustomerDO toEntity(Customer domain) {
        CustomerDO entity = new CustomerDO();
        BeanUtils.copyProperties(domain, entity);
        return entity;
    }
}
