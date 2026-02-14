package com.steelmate.domain.repository;

import com.steelmate.domain.model.peer.Peer;
import java.util.List;
import java.util.Optional;

public interface PeerRepository {
    Optional<Peer> findById(Long id);
    List<Peer> findAll();
    void save(Peer peer);
    void deleteById(Long id);
}
