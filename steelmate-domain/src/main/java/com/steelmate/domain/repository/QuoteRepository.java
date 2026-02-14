package com.steelmate.domain.repository;

import com.steelmate.domain.model.quote.Quote;
import java.util.Optional;

public interface QuoteRepository {
    Optional<Quote> findById(Long id);

    java.util.List<Quote> findAll();

    java.util.List<Quote> findByStatus(String status);

    void save(Quote quote);
}
