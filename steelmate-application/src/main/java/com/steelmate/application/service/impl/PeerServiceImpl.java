package com.steelmate.application.service.impl;

import com.steelmate.application.service.PeerService;
import com.steelmate.domain.model.peer.Peer;
import com.steelmate.domain.repository.PeerRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;

@Service
@RequiredArgsConstructor
public class PeerServiceImpl implements PeerService {

    private final PeerRepository repository;

    @Override
    public List<Peer> listAll() {
        return repository.findAll();
    }

    @Override
    @Transactional
    public void save(Peer peer) {
        repository.save(peer);
    }

    @Override
    @Transactional
    public void delete(Long id) {
        repository.deleteById(id);
    }
}
