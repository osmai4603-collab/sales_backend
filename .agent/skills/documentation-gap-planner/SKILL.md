---
name: documentation-gap-planner
description: >-
  Analyzes any software project's codebase against its existing documentation to
  identify undocumented concepts, API/config drift, and missing platform or
  operational guides, then produces or executes a phased SSOT-compliant
  documentation plan. Technology-neutral and portable across operating systems
  (Linux, macOS, Windows) and project stacks. Use when the user asks to analyze
  what concepts need documentation, plan documentation updates, or align docs
  with code.
---

# Documentation Gap Planner

Systematically compare a repository's live codebase (entry points, interfaces, configuration, shared infrastructure, background jobs, and operational controls) against its existing documentation to surface undocumented concepts and execute a phased, Single Source of Truth (SSOT) documentation plan.

## Portability Rules (Cross-OS & Cross-Project)

- **Operating-System Neutrality (Linux, macOS, Windows):**
  - Use relative Markdown links with forward slashes (`/`) from the containing document's location. Never write `file://` URIs, Unix home paths, Windows drive paths, or UNC paths in project documentation.
  - Match exact filename casing when referencing or linking files (Linux filesystems are case-sensitive).
  - Do not assume POSIX-only shells or build tools (`Makefile`, `bash`, `grep`) are available; adapt verification commands to the host OS and the project's native toolchain.
- **Project & Stack Neutrality:**
  - Do not assume a specific language, framework, or folder layout. Discover the repository's actual entry points, modules, configuration mechanisms, and documentation roots before auditing.
  - Treat any example paths below as illustrative patterns, not required filenames.

## Workflow

### 1. Discover Documentation Roots & Governance Rules

1. Inspect the repository top level and locate existing documentation roots (e.g., root `README.md`, `docs/`, `documentation/`, `wiki/`, `specs/`, `adr/`).
2. Identify the project's SSOT map, documentation standards, language conventions (e.g., English, Arabic, or bilingual), and link-portability rules if defined.
3. Respect existing SSOT boundaries: never duplicate authoritative module/domain specs into overview docs; link to the canonical owner instead.

### 2. Audit Code-to-Doc Coverage

Inspect the live codebase and compare each area against existing documentation:

1. **Onboarding & Root Entry:** Verify whether a root `README.md` exists and covers project purpose, architecture/component overview, prerequisites, local setup/run/test commands, and links to deeper documentation.
2. **External Interfaces & Error Contracts:** Compare implemented endpoints/APIs/events (REST routes, GraphQL schemas, gRPC/Protobuf, CLI commands, or message schemas) and centralized error handling (response envelope, status codes, domain error codes) against API specs (e.g., OpenAPI, AsyncAPI, SDL).
3. **Shared Platform & Core Infrastructure:** Inspect shared/core packages (database/transaction wrappers, internal event buses, migration engines, money/precision helpers, auth/tenant middleware, shared utilities) for undocumented runtime mechanics.
4. **Configuration & Environment:** Cross-check config loaders, `.env.example` / sample config files, and direct environment variable lookups across all executables/services to list every required/optional setting, default value, and consumer.
5. **Background Workers, Jobs & Admin CLIs:** Inspect async workers, cron/scheduled jobs, queues/outboxes, and administrative CLIs for undocumented loops, concurrency/timeout settings, and operational procedures.
6. **Observability, Health & SLOs:** Check health/readiness endpoints, metrics, tracing/correlation IDs, structured logging fields, alerting thresholds, and Service Level Objectives (SLOs).
7. **Open Architectural Trade-offs & Release Readiness:** Review recent audit reports, ADRs, and release checklists for undocumented trade-offs, deprecated/parallel code paths, or unverified operational evidence.

### 3. Build or Execute the Phased Plan

Organize findings into a phased plan tailored to the project's SSOT structure:

- **Phase 1 — Entry & Configuration:** Root `README.md` and unified configuration reference.
- **Phase 2 — Interfaces & Error Contracts:** Sync API/event specifications with live routes, permissions, and error schemas.
- **Phase 3 — Platform, Runtime & Observability:** Document shared infrastructure primitives, background workers/CLIs, and observability/SLOs.
- **Phase 4 — Governance & Sign-off:** Document open architectural trade-offs, register new docs in the project's SSOT index, and verify release-readiness links.

Before creating or editing project documentation, confirm with the user:

- Target language(s) for new or updated documents.
- Whether to execute all phases or start with a specific phase.

## Validation

After creating or updating documentation:

1. Verify all relative Markdown links resolve to existing files or directories using forward slashes (`/`), with no `file://` or machine-specific absolute paths.
2. Confirm every live API endpoint/command/config key discovered in the codebase is accounted for in the corresponding specification or reference.
3. Confirm every new document is linked from the project's main documentation index / SSOT map (if one exists).
4. Run any repository-defined documentation, schema, linter, or architecture fitness checks applicable to the project.
