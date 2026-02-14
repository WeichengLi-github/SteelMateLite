package com.steelmate.application.service;

import com.steelmate.domain.model.peer.Peer;
import java.util.List;

public interface PeerService {
    List<Peer> listAll();
    void save(Peer peer);
    void delete(Long id);
}
