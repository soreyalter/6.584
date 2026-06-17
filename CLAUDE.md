# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## About the User

The user is learning Go for the first time through this course. They are experienced with JS/TS but new to Go. Explain Go-specific concepts (goroutines, channels, interfaces, struct methods, pointers) in terms of JS/TS analogues when helpful. Do not assume Go familiarity.

## About This Repo

MIT 6.5840 (formerly 6.824) Distributed Systems labs. The module is named `6.5840`. All source lives under `src/`.

Labs to implement (in order):
- **Lab 1**: MapReduce — `src/mr/` (coordinator + worker)
- **Lab 2**: Key/Value server — `src/kvsrv1/` (unreplicated KV with versioned puts)
- **Lab 3**: Raft consensus — `src/raft1/` (leader election, log replication, persistence, snapshots)
- **Lab 4**: Fault-tolerant KV via Raft — `src/kvraft1/`
- **Lab 5**: Sharded KV — `src/shardkv1/`

## Build & Test Commands

All commands run from `src/`:

```bash
# Run tests for a specific lab
cd src && go test ./mr/...          # Lab 1
cd src && go test ./kvsrv1/...      # Lab 2
cd src && go test ./raft1/...       # Lab 3
cd src && go test ./kvraft1/...     # Lab 4

# Run a single test by name
cd src && go test ./raft1/ -run TestInitialElection3A -v

# Run with race detector (required for grading)
cd src && go test ./raft1/ -race

# Build a plugin for MapReduce (Lab 1 apps are compiled as .so plugins)
cd src && go build -race -buildmode=plugin ../mrapps/wc.go
```

**Note**: `src/main/` files cannot be built together — each `*d.go` and `*c.go` is a standalone entry point compiled individually. IDE "redeclared main" errors in that directory are expected and harmless.

## Architecture

### Infrastructure (do not modify)
- **`src/labrpc/`** — simulated RPC network that can drop/delay/reorder messages. `ClientEnd.Call()` is how servers communicate. Returns `false` on network failure.
- **`src/labgob/`** — gob encoder for RPC; all struct fields sent over RPC must be exported (capitalized).
- **`src/tester1/`** — test harness: manages server clusters, injects failures, checks linearizability.
- **`src/raftapi/raftapi.go`** — the `Raft` interface your implementation must satisfy.

### Lab 1 — MapReduce (`src/mr/`)
Worker and Coordinator communicate via Unix socket RPC. Map apps in `src/mrapps/` are loaded as Go plugins (`.so` files). You define the RPC protocol in `rpc.go`.

### Lab 2 — KV Server (`src/kvsrv1/`)
Single-server KV store. `Put` is versioned: clients pass the current version; server rejects mismatched versions (`ErrVersion`). Key types in `src/kvsrv1/rpc/rpc.go`.

### Lab 3 — Raft (`src/raft1/`)
Implement the Raft consensus algorithm per the paper. The `Raft` struct in `raft.go` must implement the `raftapi.Raft` interface. Committed entries are sent on `applyCh` as `raftapi.ApplyMsg`. Sub-parts: 3A (elections), 3B (log replication), 3C (persistence via `labgob`), 3D (snapshots).

### Lab 4+ — KV on Raft (`src/kvraft1/`, `src/shardkv1/`)
Layers a KV service on top of Raft. The RSM (Replicated State Machine) abstraction lives in `src/kvraft1/rsm/`.

## Key Go Patterns Used in This Codebase

- **Goroutines** (`go func()`): like `async` functions but truly concurrent threads, not event-loop tasks.
- **`sync.Mutex`**: lock shared state with `mu.Lock()` / `mu.Unlock()`; use `defer mu.Unlock()` immediately after locking.
- **Channels** (`chan`): used for `applyCh` to deliver committed log entries to the service layer.
- **Interfaces**: `raftapi.Raft` is an interface — your `*Raft` struct satisfies it by implementing all its methods.
- **RPC field capitalization**: any struct field sent over RPC must start with a capital letter, or it will silently be zero on the receiver.
