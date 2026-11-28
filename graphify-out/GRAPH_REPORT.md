# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 9 files · ~5,936 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 4, .toml 1)

## Summary
- 35 nodes · 29 edges · 7 communities (5 shown, 2 thin omitted)
- Extraction: 100% EXTRACTED · 0% INFERRED · 0% AMBIGUOUS
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1c7fdb1d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Insider
- AGENTS.md
- Insider One Notification System Implementation Plan
- Progress
- Notification system architecture
- PostgreSQL schema
- Testing strategy

## God Nodes (most connected - your core abstractions)
1. `Progress` - 7 edges
2. `Insider One Notification System Implementation Plan` - 7 edges
3. `Notification system architecture` - 5 edges
4. `PostgreSQL schema` - 4 edges
5. `Testing strategy` - 2 edges
6. `graphify` - 1 edges
7. `Project Commands` - 1 edges
8. `Token & Workflow Rules` - 1 edges
9. `Current Focus` - 1 edges
10. `Milestone 0 — Bootstrap` - 1 edges

## Surprising Connections (you probably didn't know these)
- None detected - all connections are within the same source files.

## Communities (7 total, 2 thin omitted)

### Community 1 - "AGENTS.md"
Cohesion: 0.50
Nodes (3): graphify, Project Commands, Token & Workflow Rules

### Community 2 - "Insider One Notification System Implementation Plan"
Cohesion: 0.22
Nodes (7): Global constraints and execution, Insider One Notification System Implementation Plan, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Required delivery gate and time-boxed bonuses

### Community 3 - "Progress"
Cohesion: 0.29
Nodes (7): Current Focus, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Delivery gate and time-boxed bonuses, Progress

### Community 4 - "Notification system architecture"
Cohesion: 0.33
Nodes (5): Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack

### Community 5 - "PostgreSQL schema"
Cohesion: 0.40
Nodes (4): `001_init.up.sql` and `001_init.down.sql`, Optional migration, PostgreSQL schema, State transitions and atomic writes

## Knowledge Gaps
- **1 isolated node(s):** `Insider`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 27 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Progress` connect `Progress` to `Insider One Notification System Implementation Plan`?**
  _High betweenness centrality (0.123) - this node is a cross-community bridge._
- **What connects `Insider` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._