package com.steelmate.admin.controller;

import com.steelmate.application.service.PeerService;
import com.steelmate.common.api.Result;
import com.steelmate.domain.model.peer.Peer;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/v1/peers")
@RequiredArgsConstructor
public class PeerController {

    private final PeerService service;

    @GetMapping
    public Result<List<Peer>> list() {
        return Result.success(service.listAll());
    }

    @PostMapping
    public Result<Void> save(@RequestBody Peer peer) {
        service.save(peer);
        return Result.success();
    }

    @DeleteMapping("/{id}")
    public Result<Void> delete(@PathVariable Long id) {
        service.delete(id);
        return Result.success();
    }
}
