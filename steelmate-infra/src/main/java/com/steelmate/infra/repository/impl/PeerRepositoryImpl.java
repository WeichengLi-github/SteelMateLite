package com.steelmate.infra.repository.impl;

import com.steelmate.domain.model.peer.Peer;
import com.steelmate.domain.repository.PeerRepository;
import com.steelmate.infra.entity.PeerDO;
import com.steelmate.infra.mapper.PeerMapper;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.BeanUtils;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;
import java.util.stream.Collectors;

@Repository
@RequiredArgsConstructor
public class PeerRepositoryImpl implements PeerRepository {

    private final PeerMapper mapper;

    @Override
    public Optional<Peer> findById(Long id) {
        PeerDO entity = mapper.selectById(id);
        if (entity == null) return Optional.empty();
        return Optional.of(toDomain(entity));
    }

    @Override
    public List<Peer> findAll() {
        return mapper.selectList(null).stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    @Override
    public void save(Peer domain) {
        PeerDO entity = toEntity(domain);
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

    private Peer toDomain(PeerDO entity) {
        Peer domain = new Peer();
        BeanUtils.copyProperties(entity, domain);
        return domain;
    }

    private PeerDO toEntity(Peer domain) {
        PeerDO entity = new PeerDO();
        BeanUtils.copyProperties(domain, entity);
        return entity;
    }
}
